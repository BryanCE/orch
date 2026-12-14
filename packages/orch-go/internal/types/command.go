package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// DispatchToAgentOptions controls a dispatch to an agent.
type DispatchToAgentOptions struct {
	Raw     bool                 `json:"raw,omitempty"`
	Harness AdapterId            `json:"harness,omitempty"`
	Context *WorkerCallerContext `json:"context,omitempty"`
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
	Since    *int64    `json:"since,omitempty"`
	Level    *LogLevel `json:"level,omitempty"`
	Agent    *string   `json:"agent,omitempty"`
	Dispatch *string   `json:"dispatch,omitempty"`
	JSON     bool      `json:"json"`
}

// ModelRow is one model as this command displays it, numbered by its place in the shown list.
type ModelRow struct {
	Index     int64   `json:"index"`
	Spec      string  `json:"spec"`
	Label     *string `json:"label,omitempty"`
	Default   bool    `json:"default"`
	Preferred bool    `json:"preferred"`
}

// HarnessSection describes one harness and its catalogue.
type HarnessSection struct {
	ID        AdapterId  `json:"id"`
	Default   *string    `json:"default,omitempty"`
	Preferred []string   `json:"preferred"`
	Models    []ModelRow `json:"models"`
}

// ModelFilters describes what the listing was narrowed to.
type ModelFilters struct {
	QuicklistOnly bool    `json:"quicklistOnly"`
	Search        *string `json:"search,omitempty"`
}

// CatalogueReader asks one harness what it can run.
type CatalogueReader func(id AdapterId) []HarnessModel

// QueueScopeFlags contains the scope flags of orch queue add before any are resolved.
type QueueScopeFlags struct {
	Agent *string `json:"agent,omitempty"`
	Pack  *string `json:"pack,omitempty"`
	Space *string `json:"space,omitempty"`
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

// ShimBoundaryInvocation invokes the selected integration role.
type ShimBoundaryInvocation struct {
	Outcome string   `json:"outcome"`
	Role    ShimRole `json:"role"`
}

// ShimBoundaryPlan is the answer or invocation for a shim boundary.
type ShimBoundaryPlan interface{ Kind() string }

// SmokeSteps are the IO steps of the closing smoke round-trip. AwaitResult holds until the agent's
// result is stored or waitMs passes, and reports whether it is stored.
type SmokeSteps struct {
	SpawnHeadless  func(cwd, prompt string) (string, error)
	BuildPrompt    func() string
	AwaitResult    func(key string, waitMs int64) (bool, error)
	ReadResultText func(key string) (*string, error)
	Cleanup        func(key string) error
	Now            func() int64
	// TimeoutMs is the smoke deadline. Nil leaves the default in place; a pointer to zero is a zero deadline.
	TimeoutMs *int64
}

// OpenHomeRequest describes what opening one plexer home for a space or pack needs.
type OpenHomeRequest struct {
	Services DaemonContext                `json:"-"`
	Subject  HomeSubject                  `json:"subject"`
	PlexerId string                       `json:"plexerId"`
	Home     SpaceHomeRole[BackendHandle] `json:"home"`
	Cwd      string                       `json:"cwd"`
	Label    string                       `json:"label"`
	Env      map[string]string            `json:"env,omitempty"`
	Grant    *GrantAction                 `json:"grant,omitempty"`
	Actor    *string                      `json:"actor"`
}

// AgentFlags contains model selection flags.
type AgentFlags struct {
	AdapterFlag  *string `json:"adapterFlag,omitempty"`
	BackendFlag  *string `json:"backendFlag,omitempty"`
	ModelFlag    *string `json:"modelFlag,omitempty"`
	ThinkingFlag *string `json:"thinkingFlag,omitempty"`
}

// CreatedAgent is an agent created by a command.
type CreatedAgent struct {
	Key    string  `json:"key"`
	Handle string  `json:"handle"`
	Name   string  `json:"name"`
	Cwd    string  `json:"cwd"`
	Branch *string `json:"branch"`
}

// TabSpawnSpec describes an agent launch into a tab.
type TabSpawnSpec struct {
	PrepareTerminal TerminalPreparer       `json:"-"`
	Form            FormId                 `json:"form"`
	Backend         Backend[BackendHandle] `json:"-"`
	Adapter         AgentAdapter           `json:"-"`
	AdapterId       AdapterId              `json:"adapterId"`
	Name            string                 `json:"name"`
	Cwd             string                 `json:"cwd"`
	Project         string                 `json:"project"`
	Space           *string                `json:"space"`
	Workspace       *string                `json:"workspace,omitempty"`
	Group           string                 `json:"group"`
	Model           string                 `json:"model"`
	Thinking        *ThinkingLevel         `json:"thinking,omitempty"`
	Launch          LaunchPolicy           `json:"launch"`
	Placement       *TilePlacement         `json:"placement,omitempty"`
	IntoHandle      *BackendHandle         `json:"intoHandle,omitempty"`
	Key             *string                `json:"key,omitempty"`
	Env             map[string]string      `json:"env,omitempty"`
	Worktree        *AgentWorktree         `json:"worktree,omitempty"`
	Lane            *Lane                  `json:"lane"`
	Spawner         *string                `json:"spawner"`
	Owner           *string                `json:"owner"`
}

// LeasePayload is the lease held for one agent.
type LeasePayload struct {
	HolderId    string `json:"holderId"`
	HolderAlive bool   `json:"holderAlive"`
}

// LeaseStatusPayload describes the lease as recorded.
type LeaseStatusPayload struct {
	Lease      *LeasePayload `json:"lease"`
	LeaseKnown bool          `json:"leaseKnown"`
}

// CatalogueOption is one option row of a catalogue multiselect.
type CatalogueOption struct {
	Value   string  `json:"value"`
	Label   string  `json:"label"`
	Hint    *string `json:"hint,omitempty"`
	Checked bool    `json:"checked"`
}

// CataloguePicker presents a catalogue selection.
type CataloguePicker func(mode, message string, options []CatalogueOption, maxItems int64) (*[]string, error)

// SpawnPlacement describes where one spawn puts its fleet.
type SpawnPlacement struct {
	Space      *string     `json:"space"`
	Workspace  *string     `json:"workspace"`
	HomeToOpen *HomeToOpen `json:"homeToOpen"`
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
	Space        *string                     `json:"space"`
	PackRootId   *string                     `json:"packRootId"`
	CallerPlexer *string                     `json:"callerPlexer"`
	CallerHandle *string                     `json:"callerHandle"`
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
	Actor          *string                `json:"actor"`
}

// LeaseOptions contains the time and deliberate-steal options for a lease operation.
type LeaseOptions struct {
	Now   *int64 `json:"now,omitempty"`
	Steal *bool  `json:"steal,omitempty"`
}

// ReapClassification classifies a reap candidate.
type ReapClassification string

const (
	ReapClassificationDead ReapClassification = "dead"
	ReapClassificationHeld ReapClassification = "held"
	ReapClassificationIdle ReapClassification = "idle"
)

// Valid reports whether the classification is valid.
func (v ReapClassification) Valid() bool {
	return v == ReapClassificationDead || v == ReapClassificationHeld || v == ReapClassificationIdle
}

// ReapOwnership describes whether a reap candidate is leased.
type ReapOwnership interface{ Kind() string }

// ReapCandidateInput describes a candidate for reaping.
type ReapCandidateInput struct {
	Id          string        `json:"id"`
	Name        string        `json:"name"`
	HarnessId   string        `json:"harnessId"`
	CreatedAt   int64         `json:"createdAt"`
	Ownership   ReapOwnership `json:"ownership"`
	ProcessLive bool          `json:"processLive"`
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
