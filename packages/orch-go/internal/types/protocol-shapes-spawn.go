package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// SpawnRegistration is the one record a placed spawn states, over the wire: the shape of SPAWN_REGISTRATION in
// packages/orch/src/protocol/shapes/spawn.ts, field for field, with the json keys of its zod object.
type SpawnRegistration struct {
	Form      FormId              `json:"form"`
	Extension *string             `json:"extension,omitempty"`
	Key       string              `json:"key"`
	HarnessID string              `json:"harnessId"`
	BackendID *string             `json:"backendId,omitempty"`
	Placed    bool                `json:"placed"`
	Handle    *string             `json:"handle,omitempty"`
	Cwd       string              `json:"cwd"`
	Project   *string             `json:"project"`
	Name      string              `json:"name"`
	Space     *string             `json:"space,omitempty"`
	Model     string              `json:"model"`
	Thinking  *ThinkingLevel      `json:"thinking,omitempty"`
	Spawner   *string             `json:"spawner"`
	Owner     *string             `json:"owner,omitempty"`
	Worktree  *AgentWorktree      `json:"worktree,omitempty"`
	ReadOnly  *ReadOnly           `json:"readOnly,omitempty"`
	Worker    bool                `json:"worker,omitempty"`
	Lane      *Lane               `json:"lane,omitempty"`
	Origin    *AgentOrigin        `json:"origin,omitempty"`
	Process   orchd.HostedProcess `json:"process"`
	Now       *float64            `json:"now,omitempty"`
}
