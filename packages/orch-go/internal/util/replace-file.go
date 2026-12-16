package util

import (
	"os"
	"runtime"
)

// ReplaceFile renames from to to, replacing to, as Node does on each OS. On Windows the rename has POSIX
// semantics, so a reader that holds to open with delete sharing does not block it.
func ReplaceFile(from, to string) error {
	if runtime.GOOS != "windows" {
		return os.Rename(from, to)
	}
	if err := renamePosix(from, to); err != nil {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
	}
	return nil
}
