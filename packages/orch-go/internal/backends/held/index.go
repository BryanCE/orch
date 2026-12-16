// Package held is the environment of an agent whose PTY this host's orchd holds.
//
// orchd launches the harness's interactive command in a PTY it owns and keeps it running
// for as long as orchd runs, so a viewer can attach to the live screen from any host. The
// held process is the agent's recorded process here; when the PTY's program exits, the
// liveness tick sees that process gone. The handle is the PTY program's pid.
//
// Only orchd starts a held agent, through StartHeldAgent: the PTY lives in orchd's
// own process, so `spawn` from any other process has nothing to hold it.
package held

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// heldBackendID is the id of the held backend.
const heldBackendID = types.BackendIdHeld

// heldHandle is a held agent's handle: its PTY program's pid.
type heldHandle = types.PlacedHandle

// heldPid is the pid a held handle records, absent when the handle is not a pid.
func heldPid(handle heldHandle) orchd.Optional[int64] {
	pid, err := strconv.ParseFloat(strings.TrimSpace(string(handle)), 64)
	if err != nil || !js.IsSafeInteger(pid) || pid <= 0 {
		return orchd.Optional[int64]{}
	}
	return orchd.Some(int64(pid))
}

// heldPtys are orchd's PTYs, by the pid a held handle records. They live in orchd's memory alone, so only
// the backend orchd builds holds them.
type heldPtys struct{ ptys types.HeldPtysByPid }

func (h heldPtys) require() (types.HeldPtysByPid, error) {
	if h.ptys == nil {
		return nil, fmt.Errorf("only orchd holds PTYs, so only orchd can reach one")
	}
	return h.ptys, nil
}

// HeldProgram is the program a held PTY runs.
type HeldProgram struct {
	File string   `json:"file"`
	Args []string `json:"args"`
}

// shellRun is a held PTY's program: it runs through this host's shell, quoted for that shell, as a pane would run it.
func shellRun(argv []string) HeldProgram {
	shell := host.HostShellOf(host.HostOsCurrent())
	dialect := types.ShellDialect(host.HostShellDialectOf(host.HostOsCurrent()))
	file := ""
	args := []string{}
	if len(shell) > 0 {
		file = shell[0]
		args = append(args, shell[1:]...)
	}
	return HeldProgram{File: file, Args: append(args, session.ShellCommand(dialect, argv))}
}

func requirePid(handle heldHandle) (int64, error) {
	pid := heldPid(handle)
	if !pid.Set {
		return 0, fmt.Errorf("held handle %s is not a pid", handle)
	}
	return pid.Value, nil
}

// keyBytes is the bytes a terminal reads for a key name a caller sends, and whether the name is a key.
// enterKey is the byte a terminal sends for Enter.
const enterKey = "\r"

func keyBytes(name string) (string, bool) {
	bytes, named := map[string]string{
		"Enter":  enterKey,
		"Escape": "\x1b",
		"Tab":    "\t",
		"BSpace": "\x7f",
		"Space":  " ",
		"C-c":    "\x03",
		"C-d":    "\x04",
		"C-u":    "\x15",
		"C-l":    "\x0c",
		"Up":     "\x1b[A",
		"Down":   "\x1b[B",
		"Right":  "\x1b[C",
		"Left":   "\x1b[D",
	}[name]
	return bytes, named
}

func (h heldPtys) typeInto(handle heldHandle, data string) error {
	pid, err := requirePid(handle)
	if err != nil {
		return err
	}
	ptys, err := h.require()
	if err != nil {
		return err
	}
	if !ptys.WriteToPid(pid, data) {
		return fmt.Errorf("no PTY held here runs pid %d", pid)
	}
	return nil
}

// heldInputRole sends input straight into a held agent's PTY, as a terminal attached to it would send it.
type heldInputRole struct{ heldPtys }

func (heldInputRole) Shell() types.ShellDialect {
	return types.ShellDialect(host.HostShellDialectOf(host.HostOsCurrent()))
}

func (h heldInputRole) Submit(_ context.Context, handle heldHandle, text string) error {
	if err := h.typeInto(handle, text); err != nil {
		return err
	}
	return h.typeInto(handle, enterKey)
}

func (h heldInputRole) SendKeys(_ context.Context, handle heldHandle, keys []string) error {
	for _, key := range keys {
		data, named := keyBytes(key)
		if !named {
			data = key
		}
		if err := h.typeInto(handle, data); err != nil {
			return err
		}
	}
	return nil
}

// Focus is a pane verb, refused before it gets here: a held agent lists no pane.
func (heldInputRole) Focus(_ context.Context, handle heldHandle) error {
	return fmt.Errorf("held agent %s has no pane to bring forward", handle)
}

// heldRelaunchRole ends the PTY's program and runs the command the same way, in a new PTY with
// the same directory and the environment the launch's opts build, as a held spawn does.
type heldRelaunchRole struct {
	heldPtys
	process types.ProcessRole[heldHandle]
}

func (r heldRelaunchRole) Relaunch(ctx context.Context, handle heldHandle, argv []string, opts types.BackendSpawnOpts) (types.RelaunchedProcess[heldHandle], error) {
	pid, err := requirePid(handle)
	if err != nil {
		return types.RelaunchedProcess[heldHandle]{}, err
	}
	ptys, err := r.require()
	if err != nil {
		return types.RelaunchedProcess[heldHandle]{}, err
	}
	relaunched, err := ptys.RelaunchPid(ctx, pid, shellRun(argv).Args, envPointers(heldLaunchEnv(opts, nil)))
	if err != nil {
		return types.RelaunchedProcess[heldHandle]{}, err
	}
	if relaunched == nil {
		return types.RelaunchedProcess[heldHandle]{}, fmt.Errorf("no PTY held here runs pid %d", pid)
	}
	next := heldHandle(strconv.FormatInt(*relaunched, 10))
	running, err := r.process.Running(ctx, next)
	if err != nil {
		return types.RelaunchedProcess[heldHandle]{}, err
	}
	return types.RelaunchedProcess[heldHandle]{Handle: next, Process: running}, nil
}

// heldBackend is the held backend: a harness whose PTY orchd holds.
type heldBackend struct {
	process     types.ProcessRole[heldHandle]
	input       types.AgentInputRole[heldHandle]
	relaunching types.RelaunchRole[heldHandle]
}

var _ types.Backend[heldHandle] = (*heldBackend)(nil)

// NewHeldBackend builds the held backend over the PTYs orchd holds.
func NewHeldBackend(ptys types.HeldPtysByPid) *heldBackend {
	held := heldPtys{ptys: ptys}
	process := backends.NewLocalProcessRole[heldHandle](heldPid, backends.SystemOS{})
	return &heldBackend{
		process:     process,
		input:       heldInputRole{held},
		relaunching: heldRelaunchRole{heldPtys: held, process: process},
	}
}

func (*heldBackend) ID() types.BackendId { return heldBackendID }

func (*heldBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal, types.StdioKindPipes}
}

func (*heldBackend) Install() types.Prerequisite { return types.Prerequisite{} }

func (b *heldBackend) Process() types.ProcessRole[heldHandle] { return b.process }

// Identity is nil: a held agent sits inside orchd, never inside a session a caller can be in.
func (*heldBackend) Identity() *types.EnvironmentIdentityRole { return nil }

// handleLookup is nil: the recorded handle is the pid, which is the one address of the held process.
func (*heldBackend) handleLookup() *types.HandleLookupRole[heldHandle] { return nil }

// logPruning is nil: the harness keeps its own session; orchd writes no log for a held agent.
func (*heldBackend) logPruning() *types.LogPruningRole { return nil }

func (*heldBackend) versionInfo() *types.VersionRole { return nil }

func (*heldBackend) serverInfo() *types.ServerInfoRole { return nil }

// placement is nil: the screen lives in orchd's memory and reaches a viewer through its attach
// stream, not through a role another process could read synchronously.
func (*heldBackend) placement() *types.PlacementRole[heldHandle] { return nil }

func (*heldBackend) commandPlacement() *types.CommandPlacementRole[heldHandle] { return nil }

func (*heldBackend) placementInventory() *types.PlacementInventoryRole[heldHandle] { return nil }

func (b *heldBackend) agentInput() *types.AgentInputRole[heldHandle] { return &b.input }

func (*heldBackend) Foreground() *types.ForegroundRole[heldHandle] { return nil }

func (b *heldBackend) Relaunching() *types.RelaunchRole[heldHandle] { return &b.relaunching }

func (*heldBackend) screen() *types.ScreenRole[heldHandle] { return nil }

func (*heldBackend) zooming() *types.ZoomRole[heldHandle] { return nil }

func (*heldBackend) labeling() *types.LabelRole[heldHandle] { return nil }

func (*heldBackend) agentNaming() *types.AgentNamingRole[heldHandle] { return nil }

func (*heldBackend) groupHome() *types.GroupHomeRole[heldHandle] { return nil }

func (*heldBackend) groupLayout() *types.GroupLayoutRole[heldHandle] { return nil }

func (*heldBackend) spaceHome() *types.SpaceHomeRole[heldHandle] { return nil }

// IsAvailable is false: a held agent is never chosen for a spawn, orchd starts held agents itself.
func (*heldBackend) IsAvailable(context.Context) (bool, error) { return false, nil }

func (*heldBackend) IsInsideSession() bool { return false }

// Spawn always fails: only orchd holds a PTY.
func (*heldBackend) Spawn(_ context.Context, adapter types.AgentAdapter, _ types.BackendSpawnOpts) (heldHandle, error) {
	return "", fmt.Errorf("cannot spawn a held %s agent here: only orchd holds a PTY, and it starts one when another host spawns on this one", adapter.Id)
}

// HeldKeyOf is the key a held agent runs under: its minted id, checked before anything starts.
func HeldKeyOf(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (string, error) {
	if !opts.Key.Set || !shared.IsAgentId(opts.Key.Value) {
		quoted := "undefined"
		if opts.Key.Set {
			encoded, err := json.Marshal(opts.Key.Value)
			if err != nil {
				return "", err
			}
			quoted = string(encoded)
		}
		return "", fmt.Errorf("cannot hold a %s agent under %s: a held agent runs under its minted id", adapter.Id, quoted)
	}
	return opts.Key.Value, nil
}

// HeldCwd is the directory a held agent starts in.
func HeldCwd(opts types.BackendSpawnOpts) (string, error) {
	if opts.Cwd != "" {
		return opts.Cwd, nil
	}
	return os.Getwd()
}

// processEnvironment is this process's environment.
func processEnvironment() map[string]*string {
	env := map[string]*string{}
	for _, entry := range os.Environ() {
		name, value, found := strings.Cut(entry, "=")
		if !found || name == "" {
			continue
		}
		held := value
		env[name] = &held
	}
	return env
}

// envPointers is an environment as a PTY start request carries it.
func envPointers(env map[string]string) map[string]*string {
	pointers := make(map[string]*string, len(env))
	for name, value := range env {
		held := value
		pointers[name] = &held
	}
	return pointers
}

// heldLaunchEnv is the environment a held process starts with: orchd's own, plus the agent's launch variables.
func heldLaunchEnv(opts types.BackendSpawnOpts, extra map[string]string) map[string]string {
	env := processEnvironment()
	for name, value := range HeldAgentEnv(opts) {
		held := value
		env[name] = &held
	}
	for name, value := range extra {
		held := value
		env[name] = &held
	}
	return util.DefinedEnv(env)
}

// HeldAgentEnv is the agent's own launch variables in a process orchd holds: its credential, the
// orch dir and the project, without orchd's own environment.
func HeldAgentEnv(opts types.BackendSpawnOpts) map[string]string {
	return placement.AgentLaunchEnv(opts, envPointers(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false})))
}

func launchedHere(ctx context.Context, pid int64) (backends.LaunchedAgent, error) {
	handle := strconv.FormatInt(pid, 10)
	running, err := backends.NewLocalProcessRole[heldHandle](heldPid, backends.SystemOS{}).Running(ctx, heldHandle(handle))
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	process, err := processidentity.HostedHere(running.Pid, running.StartToken)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	return backends.LaunchedAgent{Handle: handle, Process: process}, nil
}

// recordHeldAgent records a process orchd started for a new held agent, with its pid as the handle.
// A key the store already holds fails on the registration conflict.
func recordHeldAgent(ctx context.Context, records *types.AgentRecords, adapter types.AgentAdapter, opts types.BackendSpawnOpts, key string, pid int64, clock func() time.Time) (backends.LaunchedAgent, error) {
	launched, err := launchedHere(ctx, pid)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	now := types.Millis(clock())
	if err := records.RegisterSpawned(ctx, backends.UnplacedRegistration(cwd, now, heldBackendID, string(adapter.Id), key, opts, launched)); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// recordHeldProcess records a new process and handle for a held agent the store already holds.
func recordHeldProcess(ctx context.Context, records *types.AgentRecords, key string, pid int64, clock func() time.Time) (backends.LaunchedAgent, error) {
	launched, err := launchedHere(ctx, pid)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	process := types.ProcessInstance{Pid: launched.Process.Pid, StartToken: launched.Process.StartToken}
	if err := records.RecordRelaunch(ctx, key, process, launched.Handle, clock()); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// HeldRecording says whether a held process belongs to a new agent or to one the store already holds.
type HeldRecording string

const (
	heldRecordingNewAgent      HeldRecording = "new-agent"
	heldRecordingExistingAgent HeldRecording = "existing-agent"
)

// valid reports whether the recording is one of the two.
func (v HeldRecording) valid() bool {
	return v == heldRecordingNewAgent || v == heldRecordingExistingAgent
}

// RecordHeld records a held process the way recording says.
func RecordHeld(ctx context.Context, records *types.AgentRecords, recording HeldRecording, adapter types.AgentAdapter, opts types.BackendSpawnOpts, key string, pid int64, clock func() time.Time) (backends.LaunchedAgent, error) {
	switch recording {
	case heldRecordingNewAgent:
		return recordHeldAgent(ctx, records, adapter, opts, key, pid, clock)
	case heldRecordingExistingAgent:
		return recordHeldProcess(ctx, records, key, pid, clock)
	default:
		return backends.LaunchedAgent{}, fmt.Errorf("unknown held recording %s", string(recording))
	}
}

// ptyLauncher starts a held PTY under an id and kills it by that id.
type ptyLauncher interface {
	Start(ctx context.Context, id string, request types.HeldStartRequest) (int64, error)
	Kill(id string) error
}

// StartHeldAgent starts one agent's interactive harness in a PTY the holder keeps, and records it
// in this orch dir's store with the PTY program as its process. By default the command runs
// through this host's shell, as a pane would run it; program runs another instead.
func StartHeldAgent(ctx context.Context, records *types.AgentRecords, holder ptyLauncher, adapter types.AgentAdapter, opts types.BackendSpawnOpts, recording HeldRecording, program *HeldProgram, clock func() time.Time) (backends.LaunchedAgent, error) {
	var run HeldProgram
	if program != nil {
		run = *program
	} else {
		argv, err := backends.LaunchProgram(adapter, opts)
		if err != nil {
			return backends.LaunchedAgent{}, err
		}
		run = shellRun(argv)
	}
	key, err := HeldKeyOf(adapter, opts)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	cwd, err := HeldCwd(opts)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	pid, err := holder.Start(ctx, key, types.HeldStartRequest{File: run.File, Args: run.Args, Cwd: cwd, Env: envPointers(heldLaunchEnv(opts, nil))})
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	launched, err := RecordHeld(ctx, records, recording, adapter, opts, key, pid, clock)
	if err != nil {
		// An agent orch cannot record is one nothing could reach or close.
		return backends.LaunchedAgent{}, errors.Join(err, holder.Kill(key))
	}
	return launched, nil
}

// Roles is each capability this backend has beyond spawning.
func (b *heldBackend) Roles() types.BackendRoles[heldHandle] {
	return types.BackendRoles[heldHandle]{
		HandleLookup:       b.handleLookup(),
		LogPruning:         b.logPruning(),
		VersionInfo:        b.versionInfo(),
		ServerInfo:         b.serverInfo(),
		Placement:          b.placement(),
		CommandPlacement:   b.commandPlacement(),
		PlacementInventory: b.placementInventory(),
		AgentInput:         b.agentInput(),
		Foreground:         b.Foreground(),
		Relaunching:        b.Relaunching(),
		Screen:             b.screen(),
		Zooming:            b.zooming(),
		Labeling:           b.labeling(),
		AgentNaming:        b.agentNaming(),
		GroupHome:          b.groupHome(),
		GroupLayout:        b.groupLayout(),
		SpaceHome:          b.spaceHome(),
	}
}
