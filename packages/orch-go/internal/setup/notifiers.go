package setup

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const notifyOnMessage = "notifier on must be a list of: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown"

// FieldAnswer is one answered notifier field: a line of text or an argument list.
type FieldAnswer = types.NotifyCommand

// NotifierConfig is what a notifier is configured with: its answered fields and the states it fires on.
type NotifierConfig struct {
	Fields map[string]FieldAnswer
	On     []orchd.AgentState
}

// UnmarshalJSON reads the flat config object: "on" is the state list and every other key is a field answer, and a key that holds neither text nor an argument list is skipped.
func (c *NotifierConfig) UnmarshalJSON(raw []byte) error {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(raw, &members); err != nil {
		return err
	}
	*c = NotifierConfig{Fields: map[string]FieldAnswer{}}
	for name, member := range members {
		if name == "on" {
			if err := json.Unmarshal(member, &c.On); err != nil {
				return fmt.Errorf("%s", notifyOnMessage)
			}
			continue
		}
		var answer FieldAnswer
		if json.Unmarshal(member, &answer) == nil {
			c.Fields[name] = answer
		}
	}
	return nil
}

// MarshalJSON writes the flat config object.
func (c NotifierConfig) MarshalJSON() ([]byte, error) {
	members := map[string]json.RawMessage{}
	for name, answer := range c.Fields {
		encoded, err := json.Marshal(answer)
		if err != nil {
			return nil, err
		}
		members[name] = encoded
	}
	if c.On != nil {
		encoded, err := json.Marshal(c.On)
		if err != nil {
			return nil, err
		}
		members["on"] = encoded
	}
	return json.Marshal(members)
}

// NotifierSelection is one notifier picked for settings.json.
type NotifierSelection struct {
	ID             string                      `json:"id"`
	RequiredFields []types.NotifierConfigField `json:"requiredFields"`
	Config         NotifierConfig              `json:"config"`
}

// NotifierMissing names the required fields one selection left unanswered.
type NotifierMissing struct {
	ID      string   `json:"id"`
	Missing []string `json:"missing"`
}

// NotifyBuild is the entries a set of selections rendered and the selections that lacked fields.
type NotifyBuild struct {
	Entries []types.NotifyEntry `json:"entries"`
	Errors  []NotifierMissing   `json:"errors"`
}

// CollectRequiredConfig keeps only declared fields and validates their value shapes. It returns the names of the fields that are missing or invalid.
func CollectRequiredConfig(fields []types.NotifierConfigField, provided NotifierConfig) (NotifierConfig, []string) {
	config := NotifierConfig{Fields: map[string]FieldAnswer{}}
	missing := []string{}
	for _, field := range fields {
		answer, ok := provided.Fields[field.Name]
		if !ok || !validFieldAnswer(field.Name, answer) {
			missing = append(missing, field.Name)
		} else {
			config.Fields[field.Name] = answer
		}
	}
	return config, missing
}

// RenderNotifyEntry renders one selected notifier as a strict settings.json notify entry.
func RenderNotifyEntry(id string, config NotifierConfig) (types.NotifyEntry, error) {
	entry := types.NotifyEntry{ID: id}
	switch id {
	case "desktop", "sound":
	case "webhook":
		answer, ok := config.Fields["url"]
		if !ok || !validFieldAnswer("url", answer) {
			return types.NotifyEntry{}, fmt.Errorf("webhook notifier requires an http/https URL")
		}
		entry.URL = &answer.Line
	case "command":
		answer, ok := config.Fields["command"]
		if !ok || (answer.Argv != nil && len(answer.Argv) == 0) {
			return types.NotifyEntry{}, fmt.Errorf("command notifier requires a command")
		}
		entry.Command = &answer
	default:
		// Any plexer may carry a notification; no other id names a sink.
		if !slices.Contains(types.PlexerIds[:], types.BackendId(id)) {
			return types.NotifyEntry{}, fmt.Errorf("unknown notifier: %s", id)
		}
	}
	for _, state := range config.On {
		if !state.Valid() {
			return types.NotifyEntry{}, fmt.Errorf("%s", notifyOnMessage)
		}
	}
	entry.On = config.On
	return entry, nil
}

// BuildSelectedNotifyEntries validates selections and renders the valid entries.
func BuildSelectedNotifyEntries(selections []NotifierSelection) NotifyBuild {
	built := NotifyBuild{Entries: []types.NotifyEntry{}, Errors: []NotifierMissing{}}
	for _, selection := range selections {
		config, missing := CollectRequiredConfig(selection.RequiredFields, selection.Config)
		if len(missing) > 0 {
			built.Errors = append(built.Errors, NotifierMissing{ID: selection.ID, Missing: missing})
			continue
		}
		config.On = selection.Config.On
		entry, err := RenderNotifyEntry(selection.ID, config)
		if err != nil {
			continue
		}
		built.Entries = append(built.Entries, entry)
	}
	return built
}

func validFieldAnswer(name string, answer FieldAnswer) bool {
	if answer.Argv != nil {
		return name == "command" && len(answer.Argv) > 0 && !slices.Contains(answer.Argv, "")
	}
	if js.Trim(answer.Line) == "" {
		return false
	}
	if name != "url" {
		return true
	}
	parsed, err := url.Parse(answer.Line)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https")
}
