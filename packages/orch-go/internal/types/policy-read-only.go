// Package types holds types imported from another TypeScript directory.
package types

// ReadOnly is what a read-only agent is held to.
type ReadOnly struct {
	Out *string `json:"out"`
}

// ReadOnlyGate is what one read-only process runs behind.
type ReadOnlyGate struct {
	ReadOnly
	Cwd   string         `json:"cwd"`
	Tools ToolVocabulary `json:"tools"`
}

// ToolVocabulary names the harness tools a read-only agent may keep.
type ToolVocabulary struct {
	Reads     []string `json:"reads"`
	Writes    []string `json:"writes"`
	PathField string   `json:"pathField"`
	Shells    []string `json:"shells"`
}
