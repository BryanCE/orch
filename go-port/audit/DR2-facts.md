BUG | packages/orch-go/internal/setup/smoke/smoke.go:188 | ts packages/orch/src/setup/smoke.ts:74 accepts `steps.timeoutMs: 0` and uses it as the smoke deadline | Go treats zero as unset and keeps the default timeout | represent timeout override presence separately (or use a nullable timeout) and apply an explicitly supplied zero

CHECKED: reportUntilAccepted, requestOutcome, requestOnce, reportOnce, untilReached; spawnHeadlessSmokeAgent, buildSmokePrompt, readSmokeResult, closeSmokeAgent, awaitSmokeResult, defaultSmokeSteps, withOverrides, RunSetupSmoke; awaitAgentsUp
