package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// SpawnRegistration is the one record a placed spawn states, over the wire: the shape of SPAWN_REGISTRATION in
// packages/orch/src/protocol/shapes/spawn.ts, field for field, with the json keys of its zod object.
type SpawnRegistration struct {
	Form      FormId                              `json:"form"`
	Extension orchd.Optional[string]              `json:"extension,omitzero"`
	Key       string                              `json:"key"`
	HarnessID string                              `json:"harnessId"`
	BackendID orchd.Optional[string]              `json:"backendId,omitzero"`
	Placed    bool                                `json:"placed"`
	Handle    orchd.Optional[string]              `json:"handle,omitzero"`
	Cwd       string                              `json:"cwd"`
	Project   orchd.Optional[string]              `json:"project"`
	Name      string                              `json:"name"`
	Space     string                              `json:"space,omitempty"`
	Model     string                              `json:"model"`
	Thinking  orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
	Spawner   orchd.Optional[string]              `json:"spawner"`
	Owner     string                              `json:"owner,omitempty"`
	Worktree  *AgentWorktree                      `json:"worktree,omitempty"`
	ReadOnly  *ReadOnly                           `json:"readOnly,omitempty"`
	Worker    bool                                `json:"worker,omitempty"`
	Lane      orchd.Optional[Lane]                `json:"lane,omitzero"`
	Origin    *AgentOrigin                        `json:"origin,omitempty"`
	Process   orchd.HostedProcess                 `json:"process"`
	Now       orchd.Optional[float64]             `json:"now,omitzero"`
}
