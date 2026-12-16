package util

import (
	"errors"
	"syscall"
)

// FileIndex is the file's identity on its volume, as Node reads it into stat.ino: a rename of a new file
// over path gives it a new index.
func FileIndex(path string) (index uint64, err error) {
	file, err := openShared(path)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &info); err != nil {
		return 0, err
	}
	return uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow), nil
}
