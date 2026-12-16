package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"net/http"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestCheckOrchReleaseParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/doctor/release.ts") {
		if c.Fn != "CheckOrchRelease" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		var update *types.UpdateSettings
		if len(c.Args) > 0 && string(c.Args[0]) != "null" {
			update = new(types.UpdateSettings)
			*update = parity.Arg[types.UpdateSettings](t, c, 0)
		}
		parity.Same(t, c, doctor.CheckOrchRelease(context.Background(), update, util.PackageManifest{}, http.DefaultClient))
	}
}
