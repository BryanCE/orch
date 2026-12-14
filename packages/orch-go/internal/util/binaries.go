package util

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Binary is the base name of one Go binary that an orch install ships beside its siblings.
type Binary string

// BinaryOrch is the orch CLI.
const BinaryOrch Binary = "orch"

// BinaryOrchd is the orch daemon.
const BinaryOrchd Binary = "orchd"

// BinaryDing is the notification helper, orch-ding.
const BinaryDing Binary = "orch-ding"

// BinaryClaudeHook is the Claude Code hook helper, orch-claude-hook.
const BinaryClaudeHook Binary = "orch-claude-hook"

// BinaryCodexNotify is the Codex notification helper, orch-codex-notify.
const BinaryCodexNotify Binary = "orch-codex-notify"

// Binaries lists every Go binary an orch install ships, longest name first, so that a prefix match
// on a file name finds the longest binary it starts with.
var Binaries = []Binary{BinaryClaudeHook, BinaryCodexNotify, BinaryDing, BinaryOrchd, BinaryOrch}

// SiblingOf returns the path of the want binary in the directory of executable. The base name of
// executable must start with one of Binaries; the rest of that base name is the install's suffix,
// such as -go or -go.exe or nothing, and the sibling carries the same suffix. Any other base name is
// an error.
func SiblingOf(executable string, want Binary) (string, error) {
	base := filepath.Base(executable)
	for _, name := range Binaries {
		if strings.HasPrefix(base, string(name)) {
			suffix := base[len(name):]
			return filepath.Join(filepath.Dir(executable), string(want)+suffix), nil
		}
	}
	return "", fmt.Errorf("%s is not an orch binary, so its siblings cannot be found", base)
}

// runningExecutable is the operating system's answer to which binary is running. It is the one seam
// Sibling asks through, and RunAs replaces it for tests.
var runningExecutable = os.Executable

// RunAs makes Sibling answer as if executable were the running binary, until the returned
// function is called. It is for tests: a test binary is not one of an install's binaries.
func RunAs(executable string) (restore func()) {
	previous := runningExecutable
	runningExecutable = func() (string, error) { return executable, nil }
	return func() { runningExecutable = previous }
}

// Sibling returns the path of the want binary beside the running executable. When the executable
// path exists, its symlinks are resolved first, so a link into the install finds the install's own
// directory.
func Sibling(want Binary) (string, error) {
	executable, err := Executable()
	if err != nil {
		return "", err
	}
	return SiblingOf(executable, want)
}

// Executable is the path of the running binary. When that path exists its symlinks are resolved, so
// a link into the install answers with the install's own file.
func Executable() (string, error) {
	executable, err := runningExecutable()
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(executable); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return executable, nil
		}
		return "", err
	}
	return filepath.EvalSymlinks(executable)
}
