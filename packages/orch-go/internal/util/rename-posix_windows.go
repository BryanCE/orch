package util

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	fileRenameInfoEx      = 22
	renameReplaceIfExists = 0x1
	renamePosixSemantics  = 0x2
	deleteAccess          = 0x10000
)

var setFileInformationByHandle = syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")

// renameAttempts bounds the retries of a rename that another process blocks for a moment, as cmd/go's robustio
// does: an antivirus scan opens a new file without delete sharing. 12 attempts wait about one second in all.
const renameAttempts = 12

// renamePosix renames from to to. Where Windows refuses because a reader holds to, it renames with POSIX
// semantics, the rename Node makes, and tries again while another process holds the file for a moment.
func renamePosix(from, to string) error {
	if err := os.Rename(from, to); !errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
		return err
	}
	delay := time.Millisecond
	for attempt := 1; ; attempt++ {
		err := renameOnce(from, to)
		if attempt == renameAttempts || !errors.Is(err, syscall.ERROR_ACCESS_DENIED) && !errors.Is(err, syscall.Errno(32)) {
			return err
		}
		time.Sleep(delay)
		delay = min(2*delay, 200*time.Millisecond)
	}
}

// renameOnce renames from to to through FILE_RENAME_INFO_EX with POSIX semantics.
func renameOnce(from, to string) (err error) {
	source, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	handle, err := syscall.CreateFile(source, deleteAccess|syscall.SYNCHRONIZE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, syscall.CloseHandle(handle)) }()
	info, err := renameInfo(to)
	if err != nil {
		return err
	}
	if done, _, callErr := setFileInformationByHandle.Call(uintptr(handle), fileRenameInfoEx, uintptr(unsafe.Pointer(&info[0])), uintptr(len(info))); done == 0 {
		return callErr
	}
	return nil
}

// renameInfo is a FILE_RENAME_INFO_EX that names to: Flags, RootDirectory, FileNameLength, FileName.
func renameInfo(to string) ([]byte, error) {
	absolute, err := filepath.Abs(to)
	if err != nil {
		return nil, err
	}
	name, err := syscall.UTF16FromString(absolute)
	if err != nil {
		return nil, err
	}
	pointer := int(unsafe.Sizeof(uintptr(0)))
	lengthAt := 2 * pointer
	nameAt := lengthAt + 4
	info := make([]byte, nameAt+2*len(name))
	binary.LittleEndian.PutUint32(info[0:], renameReplaceIfExists|renamePosixSemantics)
	binary.LittleEndian.PutUint32(info[lengthAt:], uint32(2*(len(name)-1)))
	for index, unit := range name {
		binary.LittleEndian.PutUint16(info[nameAt+2*index:], unit)
	}
	return info, nil
}
