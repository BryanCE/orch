package buildstamp_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestBuildCommitParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/build-stamp.ts") {
		if call.Fn != "buildCommit" {
			t.Fatalf("unknown function %q", call.Fn)
		}
		parity.Same(t, call, buildstamp.BuildCommit())
	}
}
