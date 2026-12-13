// Package pi contains pi-specific vocabulary and identity.
package pi

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// PiTools are pi's built-in tools.
var PiTools = types.ToolVocabulary{Reads: []string{"read", "grep", "find", "ls"}, Writes: []string{"edit", "write"}, PathField: "path", Shells: []string{"bash", "powershell"}}

// PiIdentity identifies pi and its settle signal.
var PiIdentity = types.HarnessIdentity{AgentID: "pi", SettleEvent: "agent_settled", Tools: PiTools}
