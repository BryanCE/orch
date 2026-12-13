package units

import (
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
			"MS_PER_SECOND": MSPerSecond, "SECONDS_PER_MINUTE": SecondsPerMinute,
			"MINUTES_PER_HOUR": MinutesPerHour, "HOURS_PER_DAY": HoursPerDay,
			"SECONDS_PER_HOUR": SecondsPerHour, "SECONDS_PER_DAY": SecondsPerDay,
			"MS_PER_MINUTE": MSPerMinute, "MS_PER_HOUR": MSPerHour, "MS_PER_DAY": MSPerDay,
			"NS_PER_MS": NSPerMS, "BYTES_PER_KIB": BytesPerKiB, "KIB_PER_MIB": KiBPerMiB,
			"BYTES_PER_MIB": BytesPerMiB, "PERCENT": Percent,
			"PRIVATE_FILE_MODE": PrivateFileMode, "PRIVATE_DIR_MODE": PrivateDirMode,
			"EXECUTABLE_FILE_MODE": ExecutableFileMode,
		}
		parity.Same(t, call, got)
	}
}
