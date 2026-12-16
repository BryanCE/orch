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
	ID             types.NotifySinkId    `json:"id"`
	RequiredFields []orchd.NotifierField `json:"requiredFields"`
	Config         NotifierConfig        `json:"config"`
}

// notifierMissing names the required fields one selection left unanswered.
type notifierMissing struct {
	ID      types.NotifySinkId `json:"id"`
	Missing []string           `json:"missing"`
}

// notifyBuild is the entries a set of selections rendered and the selections that lacked fields.
type notifyBuild struct {
	Entries []types.NotifyEntry `json:"entries"`
	Errors  []notifierMissing   `json:"errors"`
}

// collectRequiredConfig keeps only declared fields and validates their value shapes. It returns the names of the fields that are missing or invalid.
func collectRequiredConfig(fields []orchd.NotifierField, provided NotifierConfig) (NotifierConfig, []string) {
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

// renderNotifyEntry renders one selected notifier as a strict settings.json notify entry.
func renderNotifyEntry(id types.NotifySinkId, config NotifierConfig) (types.NotifyEntry, error) {
	entry := types.NotifyEntry{ID: id}
	if err := setNotifyTarget(&entry, string(id), config); err != nil {
		return types.NotifyEntry{}, err
	}
	if err := checkNotifyOn(config); err != nil {
		return types.NotifyEntry{}, err
	}
	entry.On = config.On
	return entry, nil
}

// setNotifyTarget fills the sink fields of entry for its notifier id, checking the answers each id needs.
func setNotifyTarget(entry *types.NotifyEntry, id string, config NotifierConfig) error {
	switch id {
	case "desktop", "sound":
	case "webhook":
		answer, ok := config.Fields["url"]
		if !ok || !validFieldAnswer("url", answer) {
			return fmt.Errorf("webhook notifier requires an http/https URL")
		}
		entry.URL = orchd.Some(answer.Line)
	case "command":
		answer, ok := config.Fields["command"]
		if !ok || (answer.Argv != nil && len(answer.Argv) == 0) {
			return fmt.Errorf("command notifier requires a command")
		}
		entry.Command = &answer
	default:
		// Any plexer may carry a notification; no other id names a sink.
		if !types.IsPlexer(types.BackendId(id)) {
			return fmt.Errorf("unknown notifier: %s", id)
		}
	}
	return nil
}

// checkNotifyOn rejects the config when any of its on-states is not a valid state.
func checkNotifyOn(config NotifierConfig) error {
	for _, state := range config.On {
		if !state.Valid() {
			return fmt.Errorf("%s", notifyOnMessage)
		}
	}
	return nil
}

// BuildSelectedNotifyEntries validates selections and renders the valid entries.
func BuildSelectedNotifyEntries(selections []NotifierSelection) notifyBuild {
	built := notifyBuild{Entries: []types.NotifyEntry{}, Errors: []notifierMissing{}}
	for _, selection := range selections {
		config, missing := collectRequiredConfig(selection.RequiredFields, selection.Config)
		if len(missing) > 0 {
			built.Errors = append(built.Errors, notifierMissing{ID: selection.ID, Missing: missing})
			continue
		}
		config.On = selection.Config.On
		entry, err := renderNotifyEntry(selection.ID, config)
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
