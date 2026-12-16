package units_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestUnitsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/units.ts") {
		if call.Fn != "unitConstants" {
			t.Errorf("unknown parity function %q", call.Fn)
			continue
		}
		got := map[string]int{
			"MS_PER_SECOND": units.MSPerSecond, "SECONDS_PER_MINUTE": units.SecondsPerMinute,
			"MINUTES_PER_HOUR": units.MinutesPerHour, "HOURS_PER_DAY": units.HoursPerDay,
			"SECONDS_PER_HOUR": units.SecondsPerHour, "SECONDS_PER_DAY": units.SecondsPerDay,
			"MS_PER_MINUTE": units.MSPerMinute, "MS_PER_HOUR": units.MsPerHour, "MS_PER_DAY": units.MSPerDay,
			"NS_PER_MS": units.NSPerMS, "BYTES_PER_KIB": units.BytesPerKiB, "KIB_PER_MIB": units.KiBPerMiB,
			"BYTES_PER_MIB": units.BytesPerMiB, "PERCENT": units.Percent,
			"PRIVATE_FILE_MODE": units.PrivateFileMode, "PRIVATE_DIR_MODE": units.PrivateDirMode,
			"EXECUTABLE_FILE_MODE": units.ExecutableFileMode,
		}
		parity.Same(t, call, got)
	}
}
