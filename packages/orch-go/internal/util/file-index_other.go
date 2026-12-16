//go:build !windows

package util

import (
	"fmt"
	"os"
	"syscall"
)

// FileIndex is the file's inode, as Node reads it into stat.ino: a rename of a new file over path gives it
// a new one.
func FileIndex(path string) (uint64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	held, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("%s: the OS gives no inode", path)
	}
	return held.Ino, nil
}
