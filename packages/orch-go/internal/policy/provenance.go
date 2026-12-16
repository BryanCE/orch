package policy

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ProvenanceNode contains the parent of one agent in the provenance tree.
type ProvenanceNode struct {
	SpawnedBy orchd.Optional[string] `json:"spawnedBy"`
}

// ProvenanceOf is the provenance tree of a fleet: each agent with the agent that spawned it.
func ProvenanceOf(views map[string]orchd.AgentView) map[string]ProvenanceNode {
	lookup := make(map[string]ProvenanceNode, len(views))
	for id, view := range views {
		lookup[id] = ProvenanceNode{SpawnedBy: orchd.OfPointer(view.SpawnedBy)}
	}
	return lookup
}

// AncestorsOf walks up the provenance tree, parent first and root last.
func AncestorsOf(lookup map[string]ProvenanceNode, id string) []string {
	chain := []string{}
	seen := map[string]bool{id: true}
	node, ok := lookup[id]
	var parent orchd.Optional[string]
	if ok {
		parent = node.SpawnedBy
	}
	for parent.Set && !seen[parent.Value] {
		value := parent.Value
		chain = append(chain, value)
		seen[value] = true
		node, ok = lookup[value]
		parent = orchd.Optional[string]{}
		if ok {
			parent = node.SpawnedBy
		}
	}
	return chain
}

// DepthOf returns the number of hops from an agent up to its root.
func DepthOf(lookup map[string]ProvenanceNode, id string) int { return len(AncestorsOf(lookup, id)) }

// IsDescendantOf reports whether ancestorId appears above id.
func IsDescendantOf(lookup map[string]ProvenanceNode, id, ancestorID string) bool {
	for _, ancestor := range AncestorsOf(lookup, id) {
		if ancestor == ancestorID {
			return true
		}
	}
	return false
}
