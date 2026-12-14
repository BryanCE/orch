//go:build !windows

package policy

import "syscall"

func freeMemoryMb() int64 {
	var info syscall.Sysinfo_t
	if syscall.Sysinfo(&info) != nil {
		return 0
	}
	return int64(info.Freeram) * int64(info.Unit) / (1024 * 1024)
}
