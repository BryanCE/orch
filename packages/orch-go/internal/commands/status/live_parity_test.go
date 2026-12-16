package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestRenderLiveStatusParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/status/live.ts") {
		fleet := parity.Arg[orchd.FleetStatus](t, call, 0)
		options := parity.Arg[status.StatusTableOptions](t, call, 1)
		clock := parity.Arg[[6]int](t, call, 2)
		errorText := parity.Arg[*string](t, call, 3)
		date := time.Date(clock[0], time.Month(clock[1]+1), clock[2], clock[3], clock[4], clock[5], 0, time.Local)
		parity.Same(t, call, status.RenderLiveStatus(fleet, options, date, errorText))
	}
}
