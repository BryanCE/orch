// Package parity is the Go half of a parity test, which compares a Go port with TypeScript parity
// cases. Scripts without arguments are read from committed case files; scripts with arguments run
// because their output depends on machine-local paths or process IDs.
package parity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Call is one call recorded by a TypeScript parity script: the function's name, its arguments and
// what it returned. A result the TypeScript side left out (undefined) has no Result bytes.
type Call struct {
	Fn     string            `json:"fn"`
	Args   []json.RawMessage `json:"args"`
	Result json.RawMessage   `json:"result"`
}

// Calls returns the calls a TypeScript parity script recorded. A script that takes no argument is read
// from its committed case file under packages/orch/parity-cases, so a port needs no TypeScript runtime
// to check itself. A script that takes arguments is run, as LiveCalls runs it: its output depends on a
// path or a process id of this machine. Bad JSON and an empty list fail the test.
func Calls(t *testing.T, script string, args ...string) []Call {
	t.Helper()
	if len(args) > 0 {
		return LiveCalls(t, script, args...)
	}
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("find the Go module root: %v", err)
	}
	data, err := readRecord(filepath.Join(root, "..", "orch", "parity-cases", filepath.FromSlash(strings.TrimSuffix(strings.TrimPrefix(script, "scripts/parity/"), ".ts"))))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Fatalf("no case file for %s: run bun run parity:cases", script)
		}
		t.Fatalf("read case file for %s: %v", script, err)
	}
	return decodeCalls(t, script, "case file", data)
}

// readRecord reads the record of this OS beside the base record, where one exists, else the base record:
// what the script prints on Linux.
func readRecord(stem string) ([]byte, error) {
	if runtime.GOOS != "linux" {
		if data, err := os.ReadFile(stem + "." + runtime.GOOS + ".json"); err == nil {
			return data, nil
		}
	}
	return os.ReadFile(stem + ".json")
}

// LiveCalls runs the TypeScript parity script with `bun` from packages/orch and returns the calls it
// printed. It is for a script whose output is true only here and now: one that takes arguments, or one
// marked `// parity: live` because it reads the clock, the PATH or the home directory.
func LiveCalls(t *testing.T, script string, args ...string) []Call {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("find the Go module root: %v", err)
	}
	cmd := exec.CommandContext(t.Context(), "bun", append([]string{script}, args...)...)
	cmd.Dir = filepath.Join(root, "..", "orch")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("bun %s: %v\n%s", script, err, stderr.String())
	}
	return decodeCalls(t, script, "bun output", stdout.Bytes())
}

// ScriptPath is the absolute path of a script under packages/orch, named as Calls names it. It is for a
// script a Go test starts itself, as the child a module under test talks to.
func ScriptPath(t *testing.T, script string) string {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("find the Go module root: %v", err)
	}
	return filepath.Join(root, "..", "orch", filepath.FromSlash(script))
}

func decodeCalls(t *testing.T, script, source string, data []byte) []Call {
	t.Helper()
	var out struct {
		Calls []Call `json:"calls"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s %s: decode: %v", source, script, err)
	}
	if len(out.Calls) == 0 {
		t.Fatalf("%s %s: no calls", source, script)
	}
	return out.Calls
}

// moduleRoot walks up from the working directory to the first directory that holds a go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}

// Arg decodes the argument at index into T. A missing index or a decode error fails the test.
func Arg[T any](t *testing.T, call Call, index int) T {
	t.Helper()
	var value T
	if index < 0 || index >= len(call.Args) {
		t.Fatalf("%s: no argument %d (it has %d)", call.Fn, index, len(call.Args))
	}
	if err := json.Unmarshal(call.Args[index], &value); err != nil {
		t.Fatalf("%s: argument %d: %v", call.Fn, index, err)
	}
	return value
}

// Same checks that got, marshalled to JSON, equals the result the TypeScript function returned. A
// difference fails the test. An error goes to SameError.
func Same[T any](t *testing.T, call Call, got T) {
	t.Helper()
	if report := mismatch(call, got); report != "" {
		t.Error(report)
	}
}

// SameError checks that err equals the error the TypeScript function threw, recorded as
// {"error": <its text>}. A nil err is compared as null. A difference fails the test.
func SameError(t *testing.T, call Call, err error) {
	t.Helper()
	if report := mismatch(call, errorResultOf(err)); report != "" {
		t.Error(report)
	}
}

// errorResult is a Go error as the JSON a TypeScript throw is recorded as.
type errorResult struct {
	Error string `json:"error"`
}

// errorResultOf is err as its recorded JSON, or nil, which encodes as null, for no error.
func errorResultOf(err error) *errorResult {
	if err == nil {
		return nil
	}
	return &errorResult{Error: err.Error()}
}

// SameResult is Same for a function that returns a value and an error: the error is compared when
// there is one, the value otherwise.
func SameResult[T any](t *testing.T, call Call, got T, err error) {
	t.Helper()
	if err != nil {
		SameError(t, call, err)
		return
	}
	Same(t, call, got)
}

// mismatch returns the report for a difference between got and the recorded result, and "" when the
// two are equal. It is the comparison Same runs, kept apart so a test can check it without a failing
// sub-test, which would fail the parent test too.
func mismatch[T any](call Call, got T) string {
	gotRaw, err := json.Marshal(got)
	if err != nil {
		return fmt.Sprintf("%s: marshal the Go result: %v", call.Fn, err)
	}
	have, err := canonical(gotRaw)
	if err != nil {
		return fmt.Sprintf("%s: decode the Go result: %v", call.Fn, err)
	}
	want, err := canonical(call.Result)
	if err != nil {
		return fmt.Sprintf("%s: decode the TypeScript result: %v", call.Fn, err)
	}
	if have == want {
		return ""
	}
	args, err := json.Marshal(call.Args)
	if err != nil {
		return fmt.Sprintf("%s: marshal the args: %v", call.Fn, err)
	}
	return fmt.Sprintf("%s(%s)\n got: %s\nwant: %s", call.Fn, args, have, want)
}

// canonical is JSON in the one form two equal results share, indented for a failure report: numbers
// become float64, object keys whose value is null are dropped at every depth, and keys are sorted. Empty
// bytes, an undefined result, are null.
func canonical(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "null", nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var tree any
	if err := dec.Decode(&tree); err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(normalize(tree), "", "  ")
	return string(out), err
}

// normalize drops null-valued object keys and turns json.Number values into float64, at every depth.
// -0 becomes 0: the two are one number.
func normalize(tree any) any {
	switch x := tree.(type) {
	case map[string]any:
		for key, item := range x {
			if item == nil {
				delete(x, key)
				continue
			}
			x[key] = normalize(item)
		}
		return x
	case []any:
		for i, item := range x {
			x[i] = normalize(item)
		}
		return x
	case json.Number:
		f, err := x.Float64()
		if err != nil {
			return x
		}
		if f == 0 {
			return 0.0
		}
		return f
	default:
		return tree
	}
}

// ArgText returns the argument at index when it is a JSON string, and "" for any other JSON value, so a
// predicate over text is checked against the non-text cases the TypeScript ran.
func ArgText(t *testing.T, call Call, index int) string {
	t.Helper()
	var text string
	if json.Unmarshal(Arg[json.RawMessage](t, call, index), &text) != nil {
		return ""
	}
	return text
}

// EachCall runs check on each call as a subtest named by its function and its place in the list. A name
// that held the arguments would make a temp folder path too long for a socket on Windows.
func EachCall(t *testing.T, calls []Call, check func(t *testing.T, call Call)) {
	t.Helper()
	for index, call := range calls {
		t.Run(fmt.Sprintf("%s/%d", call.Fn, index), func(t *testing.T) { check(t, call) })
	}
}
