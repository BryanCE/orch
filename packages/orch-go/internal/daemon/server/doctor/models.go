package doctor

import (
	"strconv"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CheckHarnessModels confirms a harness still enumerates models and still offers the one orch records as its default.
func CheckHarnessModels(settings *types.OrchSettings, harness types.AdapterId, catalogue types.ModelCatalogue, packageRoot string, book *presence.Book) (types.CheckResult, error) {
	adapter, err := adapters.ResolveAdapter(harness, packageRoot, book)
	if err != nil {
		return types.CheckResult{}, err
	}
	return checkHarnessModels(settings, harness, catalogue, adapter), nil
}

func checkHarnessModels(settings *types.OrchSettings, harness types.AdapterId, catalogue types.ModelCatalogue, adapter types.AgentAdapter) types.CheckResult {
	id := "models-" + string(harness)
	label := string(harness) + " models"
	if adapter.Models == nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: string(harness) + " enumerates no catalogue of its own"}}
	}

	offered := adapter.Models.ListModels(catalogue)
	if len(offered) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: string(harness) + " lists no models - " + shared.SignedOutFix(string(harness), adapter.Install.SignIn)}}
	}

	var recorded string
	if settings != nil {
		recorded = settings.Defaults.Models[harness]
	}
	if recorded == "" {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: string(harness) + " offers " + strconv.Itoa(len(offered)) + " models but orch records no default - run: " + shared.RepickCommand(string(harness))}}
	}

	bare := policy.SplitThinkingSuffix(recorded).Bare
	for _, model := range offered {
		if model.Spec == bare {
			return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "default " + recorded + ", " + strconv.Itoa(len(offered)) + " offered"}}
		}
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: "recorded default " + bare + " is not among the " + strconv.Itoa(len(offered)) + " models " + string(harness) + " now offers - run: " + shared.RepickCommand(string(harness))}}
}
