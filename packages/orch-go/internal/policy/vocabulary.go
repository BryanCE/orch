package policy

// Vocabulary is the one place orch's own words are spelled.
var Vocabulary = map[string]string{"orch": "orch", "slave": "slave", "pack": "pack", "space": "space"}

// Term is how a term is spelled for a human.
func Term(key string) string { return Vocabulary[key] }

// RoleOf returns the agent's position in the provenance tree.
func RoleOf(agent struct {
	ID          string `json:"id"`
	RootAgentID string `json:"rootAgentId"`
}) string {
	if agent.RootAgentID == agent.ID {
		return "orch"
	}
	return "slave"
}
