package lifecycle

import "github.com/BryanCE/orch/packages/orch-go/internal/policy"

var OwnedAgentKeys = ownedAgentKeys
var StateUntil = stateUntil
var ReportReloads = reportReloads
var RestartRequest = restartRequest
var RestartLine = restartLine
var WriteRenameOutput = writeRenameOutput
var ResetResults = resetResults
var PinnedLine = pinnedLine
var PinTarget = pinTarget

type ReloadResult = reloadResult
type ClearedTuning = clearedTuning
type ClearedAgent = clearedAgent

func NewClearedTuning(agent ClearedAgent, tuning policy.Tuning) ClearedTuning {
	return clearedTuning{clearedAgent: agent, tuning: tuning}
}

var LifecycleTargets = lifecycleTargets
