// Package notify reads state from notification events.
package notify

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// hostName is the part of an event's host the payload reads.
type hostName struct {
	Name string `json:"name"`
}

// View is the fields of a notification event that text, payload and monitor code read; a field its variant does not carry stays zero.
type View struct {
	Type      string            `json:"type"`
	Key       string            `json:"key"`
	Ts        string            `json:"ts"`
	Seq       *float64          `json:"seq"`
	Agent     *string           `json:"agent"`
	Name      *string           `json:"name"`
	Space     *string           `json:"space"`
	Tab       *string           `json:"tab"`
	Model     *string           `json:"model"`
	Host      hostName          `json:"host"`
	SpawnedBy *string           `json:"spawnedBy"`
	Holder    *string           `json:"holder"`
	OldState  *string           `json:"oldState"`
	NewState  string            `json:"newState"`
	Task      *string           `json:"task"`
	Cost      *float64          `json:"cost"`
	LastError *string           `json:"lastError"`
	LastText  *string           `json:"lastText"`
	Reason    *string           `json:"reason"`
	Mail      *orchd.NotifyMail `json:"mail"`
	Event     string            `json:"event"`
	Summary   string            `json:"summary"`
	AskCount  float64           `json:"askCount"`
	GaveUp    bool              `json:"gaveUp"`
}

// ViewOf reads a notification event into its view.
func ViewOf(event orchd.NotifyEvent) (View, error) {
	var view View
	raw, err := event.MarshalJSON()
	if err != nil {
		return view, err
	}
	return view, json.Unmarshal(raw, &view)
}

// EventState returns an event's new state for transitions and questions, or nil otherwise.
func EventState(event View) *orchd.AgentState {
	switch event.Type {
	case "transition", "asking":
		if event.NewState == "" {
			return nil
		}
		state := orchd.AgentState(event.NewState)
		return &state
	default:
		return nil
	}
}
