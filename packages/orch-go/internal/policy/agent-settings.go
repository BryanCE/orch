package policy

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
)

// WritableSettingsKey names the setting that lists the other settings an agent may write.
const WritableSettingsKey = orchd.SettingsKeysWritableSettings

// guardSections are the settings that guard what an agent may do.
var guardSections = []string{"gated_commands", "denied_commands", "agents", "grants", "update"}

// IsGuardSetting reports whether key, a dotted settings path, guards what an agent may do.
func IsGuardSetting(key string) bool { return text.IsNameUnderAny(key, guardSections, ".") }

// GuardSettingRefusal explains why key is never agent-writable, or returns nil when the human may allow it.
func GuardSettingRefusal(key string) *string {
	if !IsGuardSetting(key) {
		return nil
	}
	message := key + " guards what agents may do: only you write it, and no agent is ever allowed to write it."
	return &message
}

// AgentSettings is the part of settings that controls what an agent may write.
type AgentSettings struct {
	WritableSettings []string `json:"writable_settings"`
}

// AgentSettingsInput is the settings shape consumed by the agent-write policy.
type AgentSettingsInput struct {
	Agents AgentSettings `json:"agents"`
}

// AgentMayWriteSetting reports whether a spawned agent or harness session may write key.
func AgentMayWriteSetting(settings AgentSettingsInput, key string) bool {
	if IsGuardSetting(key) {
		return false
	}
	for _, allowed := range settings.Agents.WritableSettings {
		if allowed == key {
			return true
		}
	}
	return false
}

func agentWritableKeys(settings AgentSettingsInput) []string {
	keys := make([]string, 0, len(settings.Agents.WritableSettings))
	for _, key := range settings.Agents.WritableSettings {
		if !IsGuardSetting(key) {
			keys = append(keys, key)
		}
	}
	return keys
}

// AllowAgentSetting is the allow list with key in it. Order is kept; a key is listed once.
func AllowAgentSetting(settings AgentSettingsInput, key string) []string {
	keys := agentWritableKeys(settings)
	for _, held := range keys {
		if held == key {
			return keys
		}
	}
	return append(keys, key)
}

// DisallowAgentSetting is the allow list without key.
func DisallowAgentSetting(settings AgentSettingsInput, key string) []string {
	keys := agentWritableKeys(settings)
	out := make([]string, 0, len(keys))
	for _, held := range keys {
		if held != key {
			out = append(out, held)
		}
	}
	return out
}

// AgentSettingRefusal is the refusal an agent reads when it writes a key outside its allow list.
func AgentSettingRefusal(settings AgentSettingsInput, key string) string {
	allowed := agentWritableKeys(settings)
	may := "(none)"
	if len(allowed) != 0 {
		may = strings.Join(allowed, ", ")
	}
	return key + " is operator-only for an agent. An agent may set: " + may + ". The human widens that with: orch settings allow " + key
}
