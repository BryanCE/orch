//go:build darwin

package policy

import "syscall"

func freeMemoryMb() int64 {
	freePages, err := syscall.SysctlUint32("vm.page_free_count")
	if err != nil {
		return 0
	}
	pageSize, err := syscall.SysctlUint32("hw.pagesize")
	if err != nil {
		return 0
	}
	return int64(uint64(freePages) * uint64(pageSize) / (1024 * 1024))
}
