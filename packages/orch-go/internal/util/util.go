// Package util contains shared utility functions.
package util

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
)

// ARROW is the right arrow used in display text.
const ARROW = "→"

// RemoveObjectField removes a key from a JSON object value and its ordered keys.
func RemoveObjectField(value *schema.Value, key string) {
	if value == nil || value.Kind != schema.Object {
		return
	}
	delete(value.Fields, key)
	for index, current := range value.Keys {
		if current == key {
			value.Keys = append(value.Keys[:index], value.Keys[index+1:]...)
			break
		}
	}
}

const modeBitsMask = 0o777
const waitCellBytes = 4

// MapErr converts each item in order and stops at the first error.
func MapErr[T, R any](items []T, convert func(T) (R, error)) ([]R, error) {
	results := make([]R, len(items))
	for index, item := range items {
		result, err := convert(item)
		if err != nil {
			return nil, err
		}
		results[index] = result
	}
	return results, nil
}

// Concurrently runs run over every item at once and returns each result and error at its item's index.
func Concurrently[T, R any](items []T, run func(index int, item T) (R, error)) ([]R, []error) {
	results := make([]R, len(items))
	errs := make([]error, len(items))
	var group sync.WaitGroup
	for index, item := range items {
		group.Add(1)
		go func(index int, item T) {
			defer group.Done()
			results[index], errs[index] = run(index, item)
		}(index, item)
	}
	group.Wait()
	return results, errs
}

// PackageManifest is the installed package's published name and version.
type PackageManifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ToolDir returns a tool's environment override, else its default under home.
func ToolDir(getenv func(string) string, envVar string, underHome ...string) string {
	if override := getenv(envVar); override != "" {
		return override
	}
	parts := append([]string{shared.HomeDir(getenv)}, underHome...)
	return filepath.Join(parts...)
}

func holdsOrchManifest(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return false
	}
	var manifest struct {
		Bin map[string]json.RawMessage `json:"bin"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return false
	}
	var value string
	return json.Unmarshal(manifest.Bin["orch"], &value) == nil
}

// OrchRootAbove returns the nearest orch package directory above a file, or an empty string when absent.
func OrchRootAbove(file string) string {
	dir := filepath.Dir(file)
	for range 16 {
		if holdsOrchManifest(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
	return ""
}

// PackageRoot returns the installed package directory above its source file.
func PackageRoot(file string) (string, error) {
	root := OrchRootAbove(file)
	if root == "" {
		return "", fmt.Errorf("packageRoot: no orch package.json above %s or the orch on PATH", file)
	}
	return root, nil
}

// OrchEntrypoint returns the orch CLI binary installed beside the running executable.
func OrchEntrypoint() (string, error) { return Sibling(BinaryOrch) }

// PackageManifestAt returns the orch package's published name and version stamped into this binary at
// build time. An unstamped binary is an error.
func PackageManifestAt() (PackageManifest, error) {
	if buildstamp.PackageName == "" {
		return PackageManifest{}, errors.New("the binary was built without -ldflags -X for buildstamp.PackageName")
	}
	if buildstamp.PackageVersion == "" {
		return PackageManifest{}, errors.New("the binary was built without -ldflags -X for buildstamp.PackageVersion")
	}
	return PackageManifest{Name: buildstamp.PackageName, Version: buildstamp.PackageVersion}, nil
}

// ReinstallCommand returns the command that puts a missing shipped file back.
func ReinstallCommand(name string) string { return "npm install -g " + name }

// ShellQuote single-quotes one value for a POSIX sh command string.
func ShellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }

// ShellLine returns one POSIX shell line running argv, every element quoted.
func ShellLine(argv []string) string {
	quoted := make([]string, len(argv))
	for i, value := range argv {
		quoted[i] = ShellQuote(value)
	}
	return strings.Join(quoted, " ")
}

// BinaryPaths returns every executable named bin on PATH in the order a shell tries them.
func BinaryPaths(getenv func(string) string, bin, hostOS string) []string {
	pathValue := getenv("PATH")
	separator := string(os.PathListSeparator)
	if hostOS == "windows" {
		separator = ";"
	}
	dirs := strings.Split(pathValue, separator)
	extensions := []string{""}
	if hostOS == "windows" {
		ext := getenv("PATHEXT")
		if ext == "" {
			ext = ".EXE;.CMD;.BAT"
		}
		extensions = strings.Split(ext, ";")
	}
	var found []string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, ext := range extensions {
			candidate := filepath.Join(dir, bin+ext)
			info, err := os.Stat(candidate)
			if err != nil || (info.IsDir() && bin != "") {
				continue
			}
			if hostOS == "windows" || info.Mode()&0o111 != 0 {
				found = append(found, candidate)
			}
		}
	}
	return found
}

// BinaryPath returns the executable named bin a shell runs, or empty when PATH holds none.
func BinaryPath(getenv func(string) string, bin, hostOS string) string {
	paths := BinaryPaths(getenv, bin, hostOS)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

// BinaryStamp returns the real path and modified time of bin on PATH, or empty when absent.
func BinaryStamp(getenv func(string) string, bin, hostOS string) string {
	found := BinaryPath(getenv, bin, hostOS)
	if found == "" {
		return ""
	}
	real, err := filepath.EvalSymlinks(found)
	if err != nil {
		return ""
	}
	info, err := os.Stat(real)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s@%g", real, float64(info.ModTime().UnixNano())/1e6)
}

// BinaryOnPath reports whether an executable named bin is found on PATH.
func BinaryOnPath(getenv func(string) string, bin, hostOS string) bool {
	return BinaryPath(getenv, bin, hostOS) != ""
}

// ErrorMessage returns an error's message, or the string form of another value.
func ErrorMessage(value any) string {
	if err, ok := value.(error); ok {
		return err.Error()
	}
	return fmt.Sprint(value)
}

// ErrorTrace returns the message plus the traceback of the goroutine that calls it, for logs a human reads after the
// fact. Go keeps no traceback on an error value, so the trace is the caller's: call it where the failure is caught.
func ErrorTrace(value any) string {
	return ErrorMessage(value) + "\n" + string(debug.Stack())
}

// Collapse replaces whitespace runs with one space and trims the result.
func Collapse(value string) string { return strings.Join(js.Fields(value), " ") }

// ErrnoCode reads an error code when the value carries one.
func ErrnoCode(value any) string {
	var errno syscall.Errno
	if errors.As(asError(value), &errno) {
		return errno.Error()
	}
	return ""
}
func asError(value any) error { err, _ := value.(error); return err }

// ValueAtPath traverses string-keyed JSON objects and arrays by path.
func ValueAtPath(root any, path []any) any {
	cursor := root
	for _, step := range path {
		switch value := cursor.(type) {
		case map[string]any:
			key, ok := step.(string)
			if !ok {
				return nil
			}
			cursor = value[key]
		case []any:
			index, ok := step.(int)
			if !ok || index < 0 || index >= len(value) {
				return nil
			}
			cursor = value[index]
		default:
			return nil
		}
	}
	return cursor
}

// Sleep waits for ms milliseconds.
func Sleep(ms float64) {
	if ms > 0 {
		time.Sleep(time.Duration(ms * float64(time.Millisecond)))
	}
}

// SleepSync blocks this thread for ms milliseconds.
func SleepSync(ms float64) { Sleep(ms) }

// MapWithLimit runs work over every item with at most limit in flight; results keep item order.
func MapWithLimit[T any, R any](ctxDone <-chan struct{}, items []T, limit int, work func(T) (R, error)) ([]R, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}
	results := make([]R, len(items))
	var next int
	var mu sync.Mutex
	var firstErr error
	workers := limit
	if workers > len(items) {
		workers = len(items)
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctxDone:
					return
				default:
				}
				mu.Lock()
				index := next
				next++
				mu.Unlock()
				if index >= len(items) {
					return
				}
				value, err := work(items[index])
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
					return
				}
				results[index] = value
			}
		}()
	}
	wg.Wait()
	return results, firstErr
}

// IsUnknownArray reports whether value is an array of unknown values.
func IsUnknownArray(value any) bool { _, ok := value.([]any); return ok }

// DefinedEnv returns source entries whose values are defined.
func DefinedEnv(source map[string]*string) map[string]string {
	result := make(map[string]string)
	for key, value := range source {
		if value != nil {
			result[key] = *value
		}
	}
	return result
}

// OptionalString returns a string, or empty when absent or the wrong type.
func OptionalString(value any) string { result, _ := value.(string); return result }

// CountOf returns a count and its noun, pluralized with a trailing s unless count is one.
func CountOf(count float64, noun string) string {
	suffix := "s"
	if count == 1 {
		suffix = ""
	}
	return fmt.Sprintf("%g %s%s", count, noun, suffix)
}

// ReadJSONFile parses a JSON file, or returns nil when absent or unparseable.
func ReadJSONFile(file string) any {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil
	}
	return value
}

// ProjectRoot returns the spawner's stamp, else the working directory.
func ProjectRoot(getenv func(string) string, cwd string) string {
	if root := getenv("ORCH_PROJECT"); root != "" {
		return root
	}
	return cwd
}

// PIDAlive reports whether a positive process id exists and may be signaled.
func PIDAlive(pid any) bool {
	number, ok := pid.(float64)
	if !ok {
		if value, yes := pid.(int); yes {
			number = float64(value)
		} else {
			return false
		}
	}
	if !js.IsInteger(number) || number <= 0 {
		return false
	}
	err := exec.Command("kill", "-0", fmt.Sprintf("%.0f", number)).Run()
	if err == nil {
		return true
	}
	return errors.Is(err, fs.ErrPermission)
}

// RandomUUID is a random version 4 UUID, as node's crypto.randomUUID gives: every id orch makes for a
// dispatch, a run, a mail, a host or a task.
func RandomUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never fails: it panics when the system has no randomness
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CreateFileExclusively creates path with its content already in it, or reports that it is taken.
func CreateFileExclusively(path, content string, mode fs.FileMode) (bool, error) {
	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return false, err
	}
	staging := fmt.Sprintf("%s.%d.%s", path, os.Getpid(), hex.EncodeToString(suffix[:]))
	file, err := os.OpenFile(staging, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return false, err
	}
	_, writeErr := file.WriteString(content)
	closeErr := file.Close()
	if writeErr != nil {
		_ = os.Remove(staging)
		return false, writeErr
	}
	if closeErr != nil {
		_ = os.Remove(staging)
		return false, closeErr
	}
	if err := os.Link(staging, path); err != nil {
		_ = os.Remove(staging)
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, err
	}
	if err := os.Remove(staging); err != nil {
		return false, err
	}
	return true, nil
}

// SessionFilePath returns an absolute POSIX or Windows path, or empty when value is not one.
func SessionFilePath(value any) string {
	path, ok := value.(string)
	if !ok || path == "" {
		return ""
	}
	if filepath.IsAbs(path) || (len(path) >= 3 && ((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) && path[1] == ':' && (path[2] == '\\' || path[2] == '/')) || strings.HasPrefix(path, `\\`) {
		return path
	}
	return ""
}

// IsDirectory reports whether path is a directory now; false when it is missing or anything else.
func IsDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// EnsurePrivateDir creates a directory orch owns and tightens it if it is not private.
func EnsurePrivateDir(path string, mode fs.FileMode) error {
	if err := os.MkdirAll(path, mode); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&modeBitsMask != mode {
		return os.Chmod(path, mode)
	}
	return nil
}

// IsRecord reports whether value is a non-null object and not an array.
func IsRecord(value any) bool { _, ok := value.(map[string]any); return ok }

// StringSet returns the strings as a membership set.
func StringSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}
