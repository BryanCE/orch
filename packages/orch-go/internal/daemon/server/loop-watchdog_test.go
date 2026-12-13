package server

import (
	"testing"
	"time"
)

func TestLoopWatchdogStops(t *testing.T) {
	watchdog := StartLoopWatchdog(nil, 1<<60, 5)
	watchdog.Stop()
	time.Sleep(10 * time.Millisecond)
}
