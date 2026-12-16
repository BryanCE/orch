// Package doctor contains shared doctor checks.
package doctor

import (
	"context"
	"net/http"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const releaseCheckID = "orch-release"
const releaseCheckLabel = "orch release"

// checkOrchRelease reports whether a newer orch is out on the human's release channel.
func checkOrchRelease(ctx context.Context, update *types.UpdateSettings, installed util.PackageManifest, client *http.Client) types.CheckResult {
	if update == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: releaseCheckID, Label: releaseCheckLabel, Status: types.CheckStatusSkip, Detail: "settings unavailable"}}
	}
	if !update.Check {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: releaseCheckID, Label: releaseCheckLabel, Status: types.CheckStatusSkip, Detail: "update.check is off"}}
	}
	release, err := server.CheckRelease(ctx, *update, installed, client)
	if err != nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: releaseCheckID, Label: releaseCheckLabel, Status: types.CheckStatusWarn, Detail: err.Error()}}
	}
	if release.Newer {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: releaseCheckID, Label: releaseCheckLabel, Status: types.CheckStatusWarn, Detail: "orch " + release.Latest + " is out on the " + release.Channel + " channel; you have " + release.Installed + ". Run orch update"}}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: releaseCheckID, Label: releaseCheckLabel, Status: types.CheckStatusOk, Detail: "orch " + release.Installed + " is the newest " + release.Channel + " release"}}
}
