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
	Type      string                  `json:"type"`
	Key       string                  `json:"key"`
	Ts        string                  `json:"ts"`
	Seq       orchd.Optional[float64] `json:"seq"`
	Agent     orchd.Optional[string]  `json:"agent"`
	Name      orchd.Optional[string]  `json:"name"`
	Space     orchd.Optional[string]  `json:"space"`
	Tab       orchd.Optional[string]  `json:"tab"`
	Model     orchd.Optional[string]  `json:"model"`
	Host      hostName                `json:"host"`
	SpawnedBy string                  `json:"spawnedBy"`
	Holder    string                  `json:"holder"`
	OldState  orchd.Optional[string]  `json:"oldState"`
	NewState  string                  `json:"newState"`
	Task      orchd.Optional[string]  `json:"task"`
	Cost      orchd.Optional[float64] `json:"cost"`
	LastError orchd.Optional[string]  `json:"lastError"`
	LastText  orchd.Optional[string]  `json:"lastText"`
	Reason    orchd.Optional[string]  `json:"reason"`
	Mail      *orchd.NotifyMail       `json:"mail"`
	Event     string                  `json:"event"`
	Summary   string                  `json:"summary"`
	AskCount  float64                 `json:"askCount"`
	GaveUp    bool                    `json:"gaveUp"`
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
