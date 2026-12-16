package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ProvenanceNode contains the parent of one agent in the provenance tree.
type ProvenanceNode struct {
	SpawnedBy orchd.Optional[string] `json:"spawnedBy"`
}

// ProvenanceOf is the provenance tree of a fleet: each agent with the agent that spawned it.
func ProvenanceOf(views map[string]orchd.AgentView) map[string]ProvenanceNode {
	lookup := make(map[string]ProvenanceNode, len(views))
	for id, view := range views {
		lookup[id] = ProvenanceNode{SpawnedBy: view.SpawnedBy}
	}
	return lookup
}

// ancestorsOf walks up the provenance tree, parent first and root last.
func ancestorsOf(lookup map[string]ProvenanceNode, id string) []string {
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
func DepthOf(lookup map[string]ProvenanceNode, id string) int { return len(ancestorsOf(lookup, id)) }

// IsDescendantOf reports whether ancestorId appears above id.
func IsDescendantOf(lookup map[string]ProvenanceNode, id string, ancestorID types.AgentId) bool {
	for _, ancestor := range ancestorsOf(lookup, id) {
		if ancestor == string(ancestorID) {
			return true
		}
	}
	return false
}
