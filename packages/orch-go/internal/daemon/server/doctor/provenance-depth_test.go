package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckProvenanceDepthParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/provenance-depth.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for _, c := range calls {
		if c.Fn != "CheckProvenanceDepth" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		settings := parity.Arg[*types.OrchSettings](t, c, 0)
		got, err := doctor.CheckProvenanceDepth(context.Background(), s, settings)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, got)
	}
}
