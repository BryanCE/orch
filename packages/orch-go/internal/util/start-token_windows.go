package util

import (
	"context"
	"strconv"
)

// A start token on Windows is the process's start time in the ticks of a .NET local DateTime: 100
// nanoseconds each, counted from year 1, in local time. The TypeScript orch reads the same number.
const (
	ticksPerSecond = 10_000_000
	ticksToUnixEra = 621_355_968_000_000_000
)

// StartToken reads the start token of a process from the kernel.
func StartToken(_ context.Context, pid int) (string, bool) {
	created, ok := processCreated(pid)
	if !ok {
		return "", false
	}
	_, offset := created.Local().Zone()
	ticks := created.UnixNano()/100 + ticksToUnixEra + int64(offset)*ticksPerSecond
	return strconv.FormatInt(ticks, 10), true
}
