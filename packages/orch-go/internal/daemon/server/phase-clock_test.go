package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestPhaseClockParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/phase-clock.ts") {
		if c.Fn != "PhaseClock" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		times := parity.Arg[[]float64](t, c, 0)
		phases := parity.Arg[[]string](t, c, 1)
		index := 0
		clock := server.NewPhaseClock(func() time.Time {
			if index >= len(times) {
				return time.Unix(0, 0)
			}
			value := times[index]
			index++
			return time.Unix(0, int64(value*float64(time.Millisecond)))
		})
		for _, phase := range phases {
			clock.Lap(phase)
		}
		parity.Same(t, c, clock.Phases())
	}
}
