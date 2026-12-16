package doctor_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestCheckSkillLinksParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/skills.ts", dir)
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "checkSkillLinks":
				got := doctor.CheckSkillLinks(nil, os.DirFS(dir), nil)
				parity.SameResult(t, call, got, nil)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
