package types

import (
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// DispatchToAgentOptions controls a dispatch to an agent.
type DispatchToAgentOptions struct {
	Raw     bool                 `json:"raw,omitempty"`
	Harness AdapterId            `json:"harness,omitempty"`
	Context *workerCallerContext `json:"context,omitempty"`
	Gov     *WriteGovernance     `json:"gov,omitempty"`
}

// DaemonStatus is the daemon-status RPC result.
type DaemonStatus = orchd.DaemonStatusResult

// WriteGovernance controls write governance.
type WriteGovernance struct {
	Steal      bool `json:"steal,omitempty"`
	CrossSpace bool `json:"crossSpace,omitempty"`
}

// LogOptions selects log output.
type LogOptions struct {
	Since    orchd.Optional[int64]  `json:"since,omitzero"`
	Level    LogLevel               `json:"level,omitempty"`
	Agent    orchd.Optional[string] `json:"agent,omitzero"`
	Dispatch orchd.Optional[string] `json:"dispatch,omitzero"`
	JSON     bool                   `json:"json"`
}

// ModelFilters describes what the listing was narrowed to.
type ModelFilters struct {
	QuicklistOnly bool                   `json:"quicklistOnly"`
	Search        orchd.Optional[string] `json:"search,omitzero"`
}

// CatalogueReader asks one harness what it can run.
type CatalogueReader func(id AdapterId) []HarnessModel

// QueueScopeFlags contains the scope flags of orch queue add before any are resolved.
type QueueScopeFlags struct {
	Agent orchd.Optional[string] `json:"agent,omitzero"`
	Pack  orchd.Optional[string] `json:"pack,omitzero"`
	Space orchd.Optional[string] `json:"space,omitzero"`
}

// HarnessModelChoices describes each installed harness's model choices.
type HarnessModelChoices struct {
	Defaults  map[AdapterId]string   `json:"defaults"`
	Preferred map[AdapterId][]string `json:"preferred"`
	Allowed   map[AdapterId][]string `json:"allowed"`
}

// ShimBoundaryAnswer is the boundary answer when the selected environment has no integration role.
type ShimBoundaryAnswer struct {
	Outcome  string `json:"outcome"`
	Reason   string `json:"reason"`
	ExitCode int64  `json:"exitCode"`
	Text     string `json:"text"`
}

// SmokeSteps are the IO steps of the closing smoke round-trip. AwaitResult holds until the agent's
// result is stored or waitMs passes, and reports whether it is stored.
type SmokeSteps struct {
	SpawnHeadless  func(cwd, prompt string) (string, error)
	Prompt         string
	AwaitResult    func(key string, waitMs int64) (bool, error)
	ReadResultText func(key string) (*string, error)
	Cleanup        func(key string) error
	Now            func() time.Time
	// TimeoutMs is the smoke deadline. Nil leaves the default in place; a pointer to zero is a zero deadline.
	TimeoutMs orchd.Optional[int64]
}

// OpenHomeRequest describes what opening one plexer home for a space or pack needs.
type OpenHomeRequest struct {
	Services DaemonContext                `json:"-"`
	Subject  HomeSubject                  `json:"subject"`
	PlexerId BackendId                    `json:"plexerId"`
	Home     SpaceHomeRole[BackendHandle] `json:"home"`
	Cwd      string                       `json:"cwd"`
	Label    string                       `json:"label"`
	Env      map[string]string            `json:"env,omitempty"`
	Grant    *GrantAction                 `json:"grant,omitempty"`
	Actor    orchd.Optional[string]       `json:"actor"`
}

// AgentFlags contains model selection flags.
type AgentFlags struct {
	AdapterFlag  orchd.Optional[string] `json:"adapterFlag,omitzero"`
	BackendFlag  orchd.Optional[string] `json:"backendFlag,omitzero"`
	ModelFlag    orchd.Optional[string] `json:"modelFlag,omitzero"`
	ThinkingFlag orchd.Optional[string] `json:"thinkingFlag,omitzero"`
}

// TabSpawnSpec describes an agent launch into a tab.
type TabSpawnSpec struct {
	PrepareTerminal TerminalPreparer                    `json:"-"`
	Form            FormId                              `json:"form"`
	Backend         Backend[BackendHandle]              `json:"-"`
	Adapter         AgentAdapter                        `json:"-"`
	AdapterId       AdapterId                           `json:"adapterId"`
	Name            string                              `json:"name"`
	Cwd             string                              `json:"cwd"`
	Project         string                              `json:"project"`
	Space           orchd.Optional[string]              `json:"space"`
	Workspace       orchd.Optional[string]              `json:"workspace,omitzero"`
	Group           string                              `json:"group"`
	Model           string                              `json:"model"`
	Thinking        orchd.Optional[orchd.ThinkingLevel] `json:"thinking,omitzero"`
	Launch          LaunchPolicy                        `json:"launch"`
	Placement       *TilePlacement                      `json:"placement,omitempty"`
	IntoHandle      *BackendHandle                      `json:"intoHandle,omitempty"`
	Key             orchd.Optional[string]              `json:"key,omitzero"`
	Env             map[string]string                   `json:"env,omitempty"`
	Worktree        *AgentWorktree                      `json:"worktree,omitempty"`
	Lane            orchd.Optional[Lane]                `json:"lane"`
	Spawner         orchd.Optional[string]              `json:"spawner"`
	Owner           orchd.Optional[string]              `json:"owner"`
}

// LeasePayload is the lease held for one agent.
type LeasePayload struct {
	HolderId    AgentId `json:"holderId"`
	HolderAlive bool    `json:"holderAlive"`
}

// LeaseStatusPayload describes the lease as recorded.
type LeaseStatusPayload struct {
	Lease      *LeasePayload `json:"lease"`
	LeaseKnown bool          `json:"leaseKnown"`
}

// SpawnPlacement describes where one spawn puts its fleet.
type SpawnPlacement struct {
	Space      orchd.Optional[string] `json:"space"`
	Workspace  orchd.Optional[string] `json:"workspace"`
	HomeToOpen *HomeToOpen            `json:"homeToOpen"`
}

// HomeToOpen describes a home a fleet is owed and its approval.
type HomeToOpen struct {
	Subject HomeSubject `json:"subject"`
	Grant   GrantAction `json:"grant"`
}

// SpawnPlacementRequest contains what deciding a SpawnPlacement needs.
type SpawnPlacementRequest struct {
	Services     DaemonContext               `json:"-"`
	Backend      Backend[BackendHandle]      `json:"-"`
	Space        orchd.Optional[string]      `json:"space"`
	PackRootId   orchd.Optional[string]      `json:"packRootId"`
	CallerPlexer orchd.Optional[string]      `json:"callerPlexer"`
	CallerHandle orchd.Optional[string]      `json:"callerHandle"`
	GrantNewHome func() (GrantAction, error) `json:"-"`
}

// OpenFleetHomeRequest describes what opening a fleet home needs.
type OpenFleetHomeRequest struct {
	Services       DaemonContext          `json:"-"`
	Backend        Backend[BackendHandle] `json:"-"`
	Home           HomeToOpen             `json:"home"`
	Cwd            string                 `json:"cwd"`
	LabelDirectory string                 `json:"labelDirectory"`
	Env            map[string]string      `json:"env"`
	Actor          orchd.Optional[string] `json:"actor"`
}

// LeaseOptions contains the time and deliberate-steal options for a lease operation.
type LeaseOptions struct {
	Now   int64                `json:"now"`
	Steal orchd.Optional[bool] `json:"steal,omitzero"`
}

// PreparedAgent carries one agent between preparation phases.
type PreparedAgent struct {
	Name     string            `json:"name"`
	Cwd      string            `json:"cwd"`
	Key      string            `json:"key"`
	Launch   LaunchPolicy      `json:"launch"`
	Env      map[string]string `json:"env"`
	Worktree *AgentWorktree    `json:"worktree"`
	Handle   *BackendHandle    `json:"handle"`
}
