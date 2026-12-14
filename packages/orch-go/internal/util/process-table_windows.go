package util

import (
	"syscall"
	"time"
	"unsafe"
)

// ProcessCreated is when Windows created the process, read from the kernel.
func ProcessCreated(pid int) (time.Time, bool) {
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return time.Time{}, false
	}
	var created, exited, kernel, user syscall.Filetime
	err = syscall.GetProcessTimes(handle, &created, &exited, &kernel, &user)
	if closed := syscall.CloseHandle(handle); err == nil {
		err = closed
	}
	if err != nil {
		return time.Time{}, false
	}
	return time.Unix(0, created.Nanoseconds()), true
}

// ProcessParents is the parent pid of each process that runs now, from one snapshot of the process table.
func ProcessParents() (map[int]int, bool) {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, false
	}
	parents := map[int]int{}
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		parents[int(entry.ProcessID)] = int(entry.ParentProcessID)
	}
	if err := syscall.CloseHandle(snapshot); err != nil {
		return nil, false
	}
	return parents, true
}
