// Package sessionview reads one field of a harness's session view.
package sessionview

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// SessionViewValue returns one field of a session view, or nil when the view or field is absent.
func SessionViewValue(view *orchd.SessionView, key string) any {
	if view == nil {
		return nil
	}
	switch key {
	case "state":
		return view.State
	case "model":
		return view.Model
	case "provider":
		return view.Provider
	case "thinking":
		return view.Thinking
	case "task":
		return view.Task
	case "lastText":
		return view.LastText
	case "cost":
		return view.Cost
	case "tokens":
		return view.Tokens
	case "turns":
		return view.Turns
	case "entries":
		return view.Entries
	default:
		return nil
	}
}
