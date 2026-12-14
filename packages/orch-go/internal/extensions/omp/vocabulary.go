// Package omp contains omp-specific vocabulary and identity.
package omp

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// OmpTools are omp's built-in tools.
var OmpTools = types.ToolVocabulary{Reads: []string{"read", "grep", "glob"}, Writes: []string{"edit", "write"}, PathField: "path", Shells: []string{"bash"}}

// ompIdentity identifies omp and its settle signal.
var ompIdentity = types.HarnessIdentity{AgentID: "omp", SettleEvent: "session_stop", Tools: OmpTools}
