package doctor

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const grantSigningID = "grant-signing"
const grantSigningLabel = "Grants"

// CheckGrantSigning reports how this host approves grants, for the human to see in orch doctor.
func CheckGrantSigning(ctx context.Context, orchDir types.OrchDir, grants *types.GrantSettings, db *store.Store, now func() time.Time, getenv func(string) string, environment []string, packageRoot, goos, goarch string, runner run.Runner) types.CheckResult {
	if grants == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: grantSigningID, Label: grantSigningLabel, Status: types.CheckStatusSkip, Detail: "settings.json is unreadable, so orch cannot ask garm"}}
	}
	guard, err := registry.GuardOf(ctx, orchDir, db, *grants, now, getenv, environment, packageRoot, goos, goarch, runner)
	if err != nil {
		return grantSigningResult(nil, err.Error())
	}
	signing, err := guard.Signing(ctx)
	if err != nil {
		return grantSigningResult(nil, err.Error())
	}
	return grantSigningResult(signing, "")
}

func grantSigningResult(signing *types.GrantSigning, failure string) types.CheckResult {
	if failure != "" {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: grantSigningID, Label: grantSigningLabel, Status: types.CheckStatusFail, Detail: "no grant can be approved: " + failure}}
	}
	if signing == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: grantSigningID, Label: grantSigningLabel, Status: types.CheckStatusWarn, Detail: "not chosen: no grant can be approved. Choose in orch settings, on the grants.signer row"}}
	}
	if signing.Kind == types.SignerKind("orch") {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: grantSigningID, Label: grantSigningLabel, Status: types.CheckStatusOk, Detail: "level 1, orch's own grants: your answer in your own terminal approves a grant. garm with a signer is stronger: choose tpm, pin or hello on the grants.signer row"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: grantSigningID, Label: grantSigningLabel, Status: types.CheckStatusOk, Detail: fmt.Sprintf("level 2, garm: your %s key signs every grant; orch grant test checks it", signing.Kind)}}
}
