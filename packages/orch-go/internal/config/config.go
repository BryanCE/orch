// Package config contains internal tuning values.
package config

// PlexerTimeouts are the timeouts orch uses for plexer operations, in milliseconds.
var PlexerTimeouts = struct {
	CommandMs    int `json:"commandMs"`
	ListMs       int `json:"listMs"`
	HudMs        int `json:"hudMs"`
	HudSocketMs  int `json:"hudSocketMs"`
	AgentStartMs int `json:"agentStartMs"`
	ListCacheMs  int `json:"listCacheMs"`
	StatusPollMs int `json:"statusPollMs"`
}{5000, 3000, 2000, 500, 30000, 1500, 250}
