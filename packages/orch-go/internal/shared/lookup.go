// Package shared contains helpers shared by the CLI and orchd.
package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ViewForKey joins a presence/pane key to its agent through the minted id alone.
func ViewForKey(views map[string]orchd.AgentView, key string) *orchd.AgentView {
	view, ok := views[key]
	if !ok {
		return nil
	}
	return &view
}

// AddressOf returns the presence key an agent actually has, else its bare id.
func AddressOf(view orchd.AgentView, presenceByID map[string]orchd.PresenceEntry) string {
	if entry, ok := presenceByID[view.Id]; ok {
		return entry.Key
	}
	return view.Id
}

// IndexPresenceByID indexes presence entries by their key.
func IndexPresenceByID(presence []orchd.PresenceEntry) map[string]orchd.PresenceEntry {
	byID := make(map[string]orchd.PresenceEntry, len(presence))
	for _, entry := range presence {
		byID[entry.Key] = entry
	}
	return byID
}
