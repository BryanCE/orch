package server

import (
	"encoding/json"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LoopWatchdog samples loop delay and logs loop.stalled when the interval max exceeds stallMs.
type LoopWatchdog interface {
	Stop()
}

type loopWatchdog struct {
	stop chan struct{}
}

// StartLoopWatchdog samples loop delay; once per intervalMs, it logs loop.stalled when the interval max exceeds stallMs.
func StartLoopWatchdog(logger types.Logger, stallMs, intervalMs int64) LoopWatchdog {
	watchdog := &loopWatchdog{stop: make(chan struct{})}
	interval := time.Duration(intervalMs) * time.Millisecond
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		next := time.Now().Add(interval)
		for {
			select {
			case now := <-ticker.C:
				delay := now.Sub(next).Milliseconds()
				if delay < 0 {
					delay = 0
				}
				next = now.Add(interval)
				if delay >= stallMs {
					fields := map[string]types.LogValue{}
					for key, value := range map[string]int64{"maxDelayMs": delay, "meanDelayMs": delay, "p99DelayMs": delay} {
						encoded, _ := json.Marshal(value)
						fields[key] = types.LogValue(encoded)
					}
					logger.Warn("loop.stalled", fields, nil)
				}
			case <-watchdog.stop:
				return
			}
		}
	}()
	return watchdog
}

func (w *loopWatchdog) Stop() { close(w.stop) }
