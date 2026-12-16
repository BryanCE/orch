package policy_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAgentSettingsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/agent-settings.ts") {
		switch call.Fn {
		case "writableSettingsKey":
			parity.Same(t, call, policy.WritableSettingsKey)
		case "isGuardSetting":
			parity.Same(t, call, policy.IsGuardSetting(parity.Arg[string](t, call, 0)))
		case "guardSettingRefusal":
			parity.Same(t, call, policy.GuardSettingRefusal(parity.Arg[string](t, call, 0)))
		case "agentMayWriteSetting":
			parity.Same(t, call, policy.AgentMayWriteSetting(parity.Arg[policy.AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "allowAgentSetting":
			parity.Same(t, call, policy.AllowAgentSetting(parity.Arg[policy.AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "disallowAgentSetting":
			parity.Same(t, call, policy.DisallowAgentSetting(parity.Arg[policy.AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "agentSettingRefusal":
			parity.Same(t, call, policy.AgentSettingRefusal(parity.Arg[policy.AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
