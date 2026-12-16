package policy

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// vocabulary is the one place orch's own words are spelled.
var vocabulary = map[string]string{"orch": "orch", "slave": "slave", "pack": "pack", "space": "space"}

// Term is how a term is spelled for a human.
func Term(key string) string { return vocabulary[key] }

// RoleOf returns the agent's position in the provenance tree.
func RoleOf(agent struct {
	ID          types.AgentId `json:"id"`
	RootAgentID types.AgentId `json:"rootAgentId"`
}) string {
	if agent.RootAgentID == agent.ID {
		return "orch"
	}
	return "slave"
}
