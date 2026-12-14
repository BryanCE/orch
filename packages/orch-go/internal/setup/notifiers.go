package setup

import (
	"fmt"
	"net/url"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NotifierSelection is one notifier picked for settings.json.
type NotifierSelection struct {
	ID             string                      `json:"id"`
	RequiredFields []types.NotifierConfigField `json:"requiredFields"`
	Config         map[string]any              `json:"config"`
}

// CollectRequiredConfig keeps only declared fields and validates their adapter-specific value shapes.
func CollectRequiredConfig(fields []types.NotifierConfigField, provided map[string]any) map[string]any {
	config := map[string]any{}
	missing := []string{}
	for _, field := range fields {
		value, ok := provided[field.Name]
		if !ok || !validFieldValue(field.Name, value) {
			missing = append(missing, field.Name)
		} else {
			config[field.Name] = value
		}
	}
	if len(missing) > 0 {
		return map[string]any{"ok": false, "missing": missing}
	}
	return map[string]any{"ok": true, "config": config}
}

// RenderNotifyEntry renders one selected notifier as a strict settings.json notify entry.
func RenderNotifyEntry(id string, config map[string]any) (map[string]any, error) {
	entry := map[string]any{"id": id}
	switch id {
	case "desktop", "sound":
	case "webhook":
		value, ok := config["url"].(string)
		if !ok || !validFieldValue("url", value) {
			return nil, fmt.Errorf("webhook notifier requires an http/https URL")
		}
		entry["url"] = value
	case "command":
		command, ok := config["command"]
		if !ok {
			return nil, fmt.Errorf("command notifier requires a command")
		}
		switch value := command.(type) {
		case string:
			_ = value
		case []any:
			if len(value) == 0 {
				return nil, fmt.Errorf("command notifier requires a command")
			}
			for _, part := range value {
				if _, ok := part.(string); !ok {
					return nil, fmt.Errorf("command notifier requires a command")
				}
			}
		case []string:
			if len(value) == 0 {
				return nil, fmt.Errorf("command notifier requires a command")
			}
		default:
			return nil, fmt.Errorf("command notifier requires a command")
		}
		entry["command"] = command
	default:
		// Any plexer may carry a notification; no other id names a sink.
		if !slices.Contains(types.PlexerIds[:], types.BackendId(id)) {
			return nil, fmt.Errorf("unknown notifier: %s", id)
		}
	}
	if on, exists := config["on"]; exists {
		states, ok := on.([]any)
		if !ok {
			if typed, typedOK := on.([]string); typedOK {
				states = make([]any, len(typed))
				for i, state := range typed {
					states[i] = state
				}
			} else {
				return nil, fmt.Errorf("notifier on must be a list of: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown")
			}
		}
		valid := map[string]bool{"idle": true, "working": true, "waiting": true, "blocked": true, "asking": true, "done": true, "error": true, "aborted": true, "exited": true, "unknown": true}
		values := make([]string, len(states))
		for i, state := range states {
			text, ok := state.(string)
			if !ok || !valid[text] {
				return nil, fmt.Errorf("notifier on must be a list of: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown")
			}
			values[i] = text
		}
		entry["on"] = values
	}
	return entry, nil
}

// BuildSelectedNotifyEntries validates selections and renders the valid entries.
func BuildSelectedNotifyEntries(selections []NotifierSelection) map[string]any {
	entries := []map[string]any{}
	errors := []map[string]any{}
	for _, selection := range selections {
		collected := CollectRequiredConfig(selection.RequiredFields, selection.Config)
		if collected["ok"] == false {
			errors = append(errors, map[string]any{"id": selection.ID, "missing": collected["missing"]})
			continue
		}
		config := collected["config"].(map[string]any)
		if on, exists := selection.Config["on"]; exists {
			config["on"] = on
		}
		entry, err := RenderNotifyEntry(selection.ID, config)
		if err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	return map[string]any{"entries": entries, "errors": errors}
}

func validFieldValue(name string, value any) bool {
	switch name {
	case "url":
		text, ok := value.(string)
		if !ok || js.Trim(text) == "" {
			return false
		}
		parsed, err := url.Parse(text)
		return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https")
	case "command":
		if text, ok := value.(string); ok {
			return js.Trim(text) != ""
		}
		if parts, ok := value.([]any); ok && len(parts) > 0 {
			for _, part := range parts {
				text, ok := part.(string)
				if !ok || text == "" {
					return false
				}
			}
			return true
		}
		if parts, ok := value.([]string); ok && len(parts) > 0 {
			for _, part := range parts {
				if part == "" {
					return false
				}
			}
			return true
		}
		return false
	default:
		text, ok := value.(string)
		return ok && js.Trim(text) != ""
	}
}
