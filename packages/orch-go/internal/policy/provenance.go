package policy

// ProvenanceNode contains the parent of one agent in the provenance tree.
type ProvenanceNode struct {
	SpawnedBy *string `json:"spawnedBy"`
}

// AncestorsOf walks up the provenance tree, parent first and root last.
func AncestorsOf(lookup map[string]ProvenanceNode, id string) []string {
	chain := []string{}
	seen := map[string]bool{id: true}
	node, ok := lookup[id]
	var parent *string
	if ok {
		parent = node.SpawnedBy
	}
	for parent != nil && !seen[*parent] {
		value := *parent
		chain = append(chain, value)
		seen[value] = true
		node, ok = lookup[value]
		parent = nil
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
