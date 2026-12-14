package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// StartupSignal returns the check that a status row passes when its agent came up, by the harness's
// start-up signal: its link attached for bridge, or the status its hooks report on start for start.
// It is nil when the harness gives no start-up signal at all.
func StartupSignal(startup *orchd.HarnessTraitsStartup) func(row orchd.StatusRow) bool {
	if startup == nil {
		return nil
	}
	switch *startup {
	case orchd.Bridge:
		return func(row orchd.StatusRow) bool { return row.BridgeAttached != nil && *row.BridgeAttached }
	case orchd.Start:
		return func(row orchd.StatusRow) bool { return !row.StateFallback }
	}
	return nil
}
