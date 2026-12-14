package types

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// AdapterId is the id of an agent CLI adapter.
type AdapterId = orchd.AdapterId

// ADAPTER_IDS are the supported agent CLI adapters.
var ADAPTER_IDS = orchd.AdapterIdValues

// LifecycleVerb is a session-lifecycle verb an adapter may declare a native mechanism for.
type LifecycleVerb string

const (
	LifecycleVerbReset   LifecycleVerb = "reset"
	LifecycleVerbReload  LifecycleVerb = "reload"
	LifecycleVerbRestart LifecycleVerb = "restart"
)

// Valid reports whether the lifecycle verb is declared.
func (v LifecycleVerb) Valid() bool {
	return v == LifecycleVerbReset || v == LifecycleVerbReload || v == LifecycleVerbRestart
}

// lifecycle_verbs are the session-lifecycle verbs an adapter may declare a native mechanism for.
var lifecycle_verbs = [...]LifecycleVerb{LifecycleVerbReset, LifecycleVerbReload, LifecycleVerbRestart}

// ReadOnlyRole describes the tools a harness needs to run a read-only agent.
type ReadOnlyRole struct {
	Tools ToolVocabulary `json:"tools"`
}

// SpawnOpts are inputs shared by interactive and detached spawn commands.
type SpawnOpts struct {
	Key             *string           `json:"key,omitempty"`
	Cwd             *string           `json:"cwd,omitempty"`
	Model           *string           `json:"model,omitempty"`
	Thinking        *ThinkingLevel    `json:"thinking,omitempty"`
	PreferredModels []string          `json:"preferredModels,omitempty"`
	OrchDir         *OrchDir          `json:"orchDir,omitempty"`
	Env             map[string]string `json:"env,omitempty"`
	Tools           *string           `json:"tools,omitempty"`
	Workers         *WorkerPolicy     `json:"workers,omitempty"`
	Worker          *bool             `json:"worker,omitempty"`
	Extension       *string           `json:"extension,omitempty"`
}

// StateDetectionInput is native process/session information an adapter may use to classify state.
type StateDetectionInput struct {
	Output   *string `json:"output,omitempty"`
	ExitCode *int    `json:"exitCode,omitempty"`
	Signal   *string `json:"signal,omitempty"`
	// Key is the presence key the adapter reads its state from, when it reads presence.
	Key *string `json:"key,omitempty"`
}

// MessageRequest is a request passed to an adapter's message mechanism.
type MessageRequest struct {
	Key  string     `json:"key"`
	Text string     `json:"text"`
	Id   *string    `json:"id,omitempty"`
	Opts *SpawnOpts `json:"opts,omitempty"`
}

// ModelRequest is a request passed to an adapter when switching a live session's model.
type ModelRequest struct {
	Key   string `json:"key"`
	Model string `json:"model"`
	Id    string `json:"id"`
}

// AdapterCommand is a command a backend can execute on an adapter's behalf.
type AdapterCommand struct {
	Argv  []string `json:"argv"`
	Stdin *string  `json:"stdin,omitempty"`
}

// ShimInstallOpts configures adapter shim installation during setup.
type ShimInstallOpts struct {
	Copy *bool `json:"copy,omitempty"`
}

// ResultExtractionInput is native output supplied to an adapter for final-result extraction.
type ResultExtractionInput struct {
	Output      *string `json:"output,omitempty"`
	SessionPath *string `json:"sessionPath,omitempty"`
	// Key is the presence key the adapter reads its result from, when it reads presence.
	Key *string `json:"key,omitempty"`
	// LastMessagePath is the file passed to `codex exec --output-last-message`, when available.
	LastMessagePath *string `json:"lastMessagePath,omitempty"`
	// OutputLastMessagePath is a descriptive alias accepted by callers that keep the CLI flag name.
	OutputLastMessagePath *string `json:"outputLastMessagePath,omitempty"`
}

// SessionViewInput is input to an adapter's session-tail read.
type SessionViewInput struct {
	SessionPath *string `json:"sessionPath,omitempty"`
	Output      *string `json:"output,omitempty"`
}

// ThinkingStrategy translates and applies harness-specific thinking effort.
type ThinkingStrategy interface {
	LaunchArgs(level ThinkingLevel) []string
	Set(level ThinkingLevel)
}

// WorkerLaunchRole provides complete worker launch commands.
type WorkerLaunchRole interface {
	RestrictedInteractiveArgv(opts SpawnOpts) ([]string, error)
	RestrictedHeadlessCmd(prompt string, opts SpawnOpts) ([]string, error)
}

// HarnessRole is what every adapter does, the methods the TypeScript AgentAdapter declares beside
// its roles: build the launch commands, read an agent's state and result, and build the command
// that messages it. An adapter that reads the store for its state or result is built with its
// reader, so the two reads take ctx and return an error.
type HarnessRole interface {
	InteractiveArgv(opts SpawnOpts) ([]string, error)
	HeadlessCmd(prompt string, opts SpawnOpts) ([]string, error)
	DetectState(ctx context.Context, input StateDetectionInput) (orchd.AgentState, error)
	// Message is nil for a harness whose bridge takes messages: there is nothing to run.
	Message(request MessageRequest) *AdapterCommand
	// ExtractResult is nil when the harness has no result yet.
	ExtractResult(ctx context.Context, input ResultExtractionInput) (*string, error)
}

// modelControlRole provides running-session model control.
type modelControlRole interface {
	SetModel(request ModelRequest) *AdapterCommand
}

// lifecycleControlRole provides native session-lifecycle commands.
type lifecycleControlRole interface {
	LifecycleCmd(verb LifecycleVerb) *LifecycleCommand
}

// LifecycleCommand is a command returned by lifecycle control.
type LifecycleCommand struct {
	Text string `json:"text"`
}

// SessionViewRole reads a native session tail.
type SessionViewRole interface {
	ReadSessionView(input SessionViewInput) *orchd.SessionView
}

// workspaceTrustRole prepares workspace trust.
type workspaceTrustRole interface {
	PreTrustWorkspace(cwd string) error
}

// ShimRole installs and diagnoses an adapter shim.
type ShimRole interface {
	InstallShim(orchDir OrchDir, settings OrchSettings, logger Logger, opts *ShimInstallOpts) error
	DiagnoseShim(orchDir OrchDir, settings OrchSettings, logger Logger) (CheckResult, error)
}

// settingsFileRole keeps a harness file in step with settings.
type settingsFileRole interface {
	Sync(orchDir OrchDir, settings OrchSettings) (*string, error)
}

// defaultModelRole reports the adapter's default model string.
type defaultModelRole interface {
	DefaultModelString() *string
}

// ModelCatalogue stores model-listing answers and refreshes stale entries.
type ModelCatalogue interface {
	Read(bin string, argv []string, stdin *string) string
	Warm(ctx context.Context, bin string, argv []string, stdin *string) error
	Forget()
}

// modelCatalogueRole provides a harness's model listing.
type modelCatalogueRole interface {
	ListModels(catalogue ModelCatalogue) []orchd.HarnessModel
}

// ModelWarmRole warms a harness model catalogue.
type ModelWarmRole interface {
	WarmModels(ctx context.Context, catalogue ModelCatalogue) error
}

// AcpRole describes a binding that speaks the Agent Client Protocol over stdio.
type AcpRole interface {
	Argv(opts SpawnOpts) []string
	Env(opts SpawnOpts) map[string]string
	SharesSessions() bool
	Install() Prerequisite
}

// ResumeRole builds a terminal launch that continues a harness-native session.
type ResumeRole interface {
	Argv(opts SpawnOpts, sessionId string) ([]string, error)
}

// BridgeAction is the action on a protocol bridge message.
type BridgeAction = string

// BridgeRole describes bridge deliveries an extension applies.
type BridgeRole struct {
	Takes []BridgeAction `json:"takes"`
	Asks  bridgeAskMode  `json:"asks"`
}

// bridgeAskMode describes how an agent asks orch a question.
type bridgeAskMode string

const (
	BridgeAskModeTool bridgeAskMode = "tool"
	BridgeAskModeTurn bridgeAskMode = "turn"
)

// HookReport describes a harness hook report.
type HookReport string

const (
	HookReportStart  HookReport = "start"
	HookReportPrompt HookReport = "prompt"
)

// Valid reports whether the hook report is declared.
func (v HookReport) Valid() bool { return v == HookReportStart || v == HookReportPrompt }

// HookReportRole describes the presence reports a harness makes from its hooks.
type HookReportRole struct {
	Reports []HookReport `json:"reports"`
}

// ExtensionRole describes one way a harness session reports to orch and takes deliveries.
type ExtensionRole struct {
	Id        string          `json:"id"`
	Bridge    *BridgeRole     `json:"bridge"`
	Hooks     *HookReportRole `json:"hooks"`
	Supported *string         `json:"supported"`
}

// Extensions are the extensions a harness offers, newest first.
type Extensions []ExtensionRole

// harnessVersionRole reports the installed version of a harness.
type harnessVersionRole interface {
	Installed(timeoutMs int64) *string
}

// CompactionLaunch describes what a launch adds to compact at a configured point.
type CompactionLaunch struct {
	Env  map[string]string `json:"env"`
	Args []string          `json:"args"`
}

// CompactionRole builds the launch-time compaction point.
type CompactionRole interface {
	EnvNames() []string
	Launch(points map[string]float64, model *string) CompactionLaunch
}

// InstallCommands maps host operating systems to install commands.
type InstallCommands map[HostOs]string

// Prerequisite describes what a provider id needs to be usable.
type Prerequisite struct {
	Install     *InstallCommands `json:"install,omitempty"`
	DocsUrl     *string          `json:"docsUrl,omitempty"`
	Needs       []string         `json:"needs,omitempty"`
	SignIn      *string          `json:"signIn,omitempty"`
	Recommended *bool            `json:"recommended,omitempty"`
}

// AgentAdapter describes a supported harness and its capabilities.
type AgentAdapter struct {
	Id               AdapterId            `json:"id"`
	Harness          HarnessRole          `json:"-"`
	Install          Prerequisite         `json:"install"`
	PreferredForm    *FormId              `json:"preferredForm"`
	SkillsDir        *string              `json:"skillsDir"`
	Thinking         ThinkingStrategy     `json:"-"`
	WorkerLaunch     WorkerLaunchRole     `json:"-"`
	ModelControl     modelControlRole     `json:"-"`
	LifecycleControl lifecycleControlRole `json:"-"`
	SessionView      SessionViewRole      `json:"-"`
	WorkspaceTrust   workspaceTrustRole   `json:"-"`
	Shim             ShimRole             `json:"-"`
	SettingsFile     settingsFileRole     `json:"-"`
	DefaultModel     defaultModelRole     `json:"-"`
	Models           modelCatalogueRole   `json:"-"`
	ModelWarm        ModelWarmRole        `json:"-"`
	Compaction       CompactionRole       `json:"-"`
	Extensions       Extensions           `json:"extensions"`
	Version          harnessVersionRole   `json:"-"`
	Acp              AcpRole              `json:"-"`
	Server           HeldSessionDriver    `json:"-"`
	Resume           ResumeRole           `json:"-"`
	CommandGate      bool                 `json:"commandGate"`
	ReadOnly         ReadOnlyRole         `json:"-"`
	SessionEnvMarker *string              `json:"sessionEnvMarker,omitempty"`
	SessionIdEnv     *string              `json:"sessionIdEnv,omitempty"`
	SessionPidEnv    *string              `json:"sessionPidEnv,omitempty"`
}

// installCommandsForOs lists one install command per host operating system.
type installCommandsForOs = InstallCommands
