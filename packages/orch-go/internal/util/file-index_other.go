//go:build !windows

package util

import "syscall"

// FileIndex is the file's inode, as Node reads it into stat.ino: a rename of a new file over path gives it
// a new one.
func FileIndex(path string) (uint64, error) {
	var held syscall.Stat_t
	if err := syscall.Stat(path, &held); err != nil {
		return 0, err
	}
	return held.Ino, nil
}
