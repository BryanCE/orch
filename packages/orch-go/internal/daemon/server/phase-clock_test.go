package server

import (
	"testing"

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
		clock := NewPhaseClock(func() float64 {
			if index >= len(times) {
				return 0
			}
			value := times[index]
			index++
			return value
		})
		for _, phase := range phases {
			clock.Lap(phase)
		}
		parity.Same(t, c, clock.Phases())
	}
}
