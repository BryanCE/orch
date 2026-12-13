package policy

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestAgentSettingsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/policy/agent-settings.ts") {
		switch call.Fn {
		case "writableSettingsKey":
			parity.Same(t, call, WritableSettingsKey)
		case "isGuardSetting":
			parity.Same(t, call, IsGuardSetting(parity.Arg[string](t, call, 0)))
		case "guardSettingRefusal":
			parity.Same(t, call, GuardSettingRefusal(parity.Arg[string](t, call, 0)))
		case "agentMayWriteSetting":
			parity.Same(t, call, AgentMayWriteSetting(parity.Arg[AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "allowAgentSetting":
			parity.Same(t, call, AllowAgentSetting(parity.Arg[AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "disallowAgentSetting":
			parity.Same(t, call, DisallowAgentSetting(parity.Arg[AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		case "agentSettingRefusal":
			parity.Same(t, call, AgentSettingRefusal(parity.Arg[AgentSettingsInput](t, call, 0), parity.Arg[string](t, call, 1)))
		default:
			t.Fatalf("unknown function %q", call.Fn)
		}
	}
}
