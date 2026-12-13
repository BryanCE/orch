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
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// heldBackendID is the id of the held backend.
const heldBackendID = types.BackendIdHeld

// heldEnvironmentStamp is the environment of a held agent: it has no pane, so no labels to read
// and no blocked signal to relay.
var heldEnvironmentStamp = session.EnvironmentStamp(session.EnvironmentRoles{Labels: false, BlockedEvent: nil})

// HeldHandle is a held agent's handle: its PTY program's pid.
type HeldHandle = types.PlacedHandle

// heldPid is the pid a held handle records, or nil when the handle is not a pid.
func heldPid(handle HeldHandle) *int64 {
	pid, err := strconv.ParseFloat(strings.TrimSpace(string(handle)), 64)
	if err != nil || math.IsNaN(pid) || math.IsInf(pid, 0) || pid != math.Trunc(pid) || pid <= 0 || pid > 1<<53-1 {
		return nil
	}
	value := int64(pid)
	return &value
}

var heldPtysMutex sync.RWMutex

// heldPtys is orchd's PTYs, by the pid a held handle records. orchd binds them when it
// starts, since they live in orchd's memory alone.
var heldPtys types.HeldPtysByPid

// BindHeldPtys gives the held backend orchd's PTYs to type into and relaunch.
func BindHeldPtys(ptys types.HeldPtysByPid) {
	heldPtysMutex.Lock()
	defer heldPtysMutex.Unlock()
	heldPtys = ptys
}

func boundPtys() (types.HeldPtysByPid, error) {
	heldPtysMutex.RLock()
	defer heldPtysMutex.RUnlock()
	if heldPtys == nil {
		return nil, fmt.Errorf("only orchd holds PTYs, so only orchd can reach one")
	}
	return heldPtys, nil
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

func requirePid(handle HeldHandle) (int64, error) {
	pid := heldPid(handle)
	if pid == nil {
		return 0, fmt.Errorf("held handle %s is not a pid", handle)
	}
	return *pid, nil
}

// keyBytes is the bytes a terminal reads for each key name a caller sends.
var keyBytes = map[string]string{
	"Enter":  "\r",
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
}

func typeInto(handle HeldHandle, data string) error {
	pid, err := requirePid(handle)
	if err != nil {
		return err
	}
	ptys, err := boundPtys()
	if err != nil {
		return err
	}
	if !ptys.WriteToPid(pid, data) {
		return fmt.Errorf("no PTY held here runs pid %d", pid)
	}
	return nil
}

// heldInputRole sends input straight into a held agent's PTY, as a terminal attached to it would send it.
type heldInputRole struct{}

func (heldInputRole) Shell() types.ShellDialect {
	return types.ShellDialect(host.HostShellDialectOf(host.HostOsCurrent()))
}

func (heldInputRole) Submit(_ context.Context, handle HeldHandle, text string) error {
	if err := typeInto(handle, text); err != nil {
		return err
	}
	return typeInto(handle, keyBytes["Enter"])
}

func (heldInputRole) SendKeys(_ context.Context, handle HeldHandle, keys []string) error {
	for _, key := range keys {
		data, named := keyBytes[key]
		if !named {
			data = key
		}
		if err := typeInto(handle, data); err != nil {
			return err
		}
	}
	return nil
}

// Focus is a pane verb, refused before it gets here: a held agent lists no pane.
func (heldInputRole) Focus(_ context.Context, handle HeldHandle) error {
	return fmt.Errorf("held agent %s has no pane to bring forward", handle)
}

// heldRelaunchRole ends the PTY's program and runs the command the same way, in a new PTY with
// the same directory and the environment the launch's opts build, as a held spawn does.
type heldRelaunchRole struct{}

func (heldRelaunchRole) Relaunch(ctx context.Context, handle HeldHandle, argv []string, opts types.BackendSpawnOpts) (types.RelaunchedProcess[HeldHandle], error) {
	pid, err := requirePid(handle)
	if err != nil {
		return types.RelaunchedProcess[HeldHandle]{}, err
	}
	ptys, err := boundPtys()
	if err != nil {
		return types.RelaunchedProcess[HeldHandle]{}, err
	}
	relaunched, err := ptys.RelaunchPid(ctx, pid, shellRun(argv).Args, envPointers(HeldLaunchEnv(opts, nil)))
	if err != nil {
		return types.RelaunchedProcess[HeldHandle]{}, err
	}
	if relaunched == nil {
		return types.RelaunchedProcess[HeldHandle]{}, fmt.Errorf("no PTY held here runs pid %d", pid)
	}
	next := HeldHandle(strconv.FormatInt(*relaunched, 10))
	running, err := heldProcess.Running(ctx, next)
	if err != nil {
		return types.RelaunchedProcess[HeldHandle]{}, err
	}
	return types.RelaunchedProcess[HeldHandle]{Handle: next, Process: running}, nil
}

// heldProcess starts, probes and signals the processes of held handles.
var heldProcess types.ProcessRole[HeldHandle] = backends.NewLocalProcessRole[HeldHandle](heldPid, backends.LocalProcessDeps{})

// HeldBackend is the held backend: a harness whose PTY orchd holds.
type HeldBackend struct {
	process     types.ProcessRole[HeldHandle]
	capture     types.CaptureRole
	input       types.AgentInputRole[HeldHandle]
	relaunching types.RelaunchRole[HeldHandle]
}

var _ types.Backend[HeldHandle] = (*HeldBackend)(nil)

// NewHeldBackend builds the held backend.
func NewHeldBackend() *HeldBackend {
	return &HeldBackend{
		process:     heldProcess,
		capture:     presence.CreateBackendCaptureRole(string(heldBackendID), func() *store.Store { return nil }),
		input:       heldInputRole{},
		relaunching: heldRelaunchRole{},
	}
}

func (*HeldBackend) ID() types.BackendId { return heldBackendID }

func (*HeldBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindTerminal, types.StdioKindPipes}
}

func (*HeldBackend) Install() types.Prerequisite { return types.Prerequisite{} }

func (b *HeldBackend) Process() types.ProcessRole[HeldHandle] { return b.process }

func (b *HeldBackend) Capture() types.CaptureRole { return b.capture }

// Identity is nil: a held agent sits inside orchd, never inside a session a caller can be in.
func (*HeldBackend) Identity() *types.EnvironmentIdentityRole { return nil }

// HandleLookup is nil: the recorded handle is the pid, which is the one address of the held process.
func (*HeldBackend) HandleLookup() *types.HandleLookupRole[HeldHandle] { return nil }

// LogPruning is nil: the harness keeps its own session; orchd writes no log for a held agent.
func (*HeldBackend) LogPruning() *types.LogPruningRole { return nil }

func (*HeldBackend) VersionInfo() *types.VersionRole { return nil }

func (*HeldBackend) ServerInfo() *types.ServerInfoRole { return nil }

// Placement is nil: the screen lives in orchd's memory and reaches a viewer through its attach
// stream, not through a role another process could read synchronously.
func (*HeldBackend) Placement() *types.PlacementRole[HeldHandle] { return nil }

func (*HeldBackend) CommandPlacement() *types.CommandPlacementRole[HeldHandle] { return nil }

func (*HeldBackend) PlacementInventory() *types.PlacementInventoryRole[HeldHandle] { return nil }

func (b *HeldBackend) AgentInput() *types.AgentInputRole[HeldHandle] { return &b.input }

func (*HeldBackend) Foreground() *types.ForegroundRole[HeldHandle] { return nil }

func (b *HeldBackend) Relaunching() *types.RelaunchRole[HeldHandle] { return &b.relaunching }

func (*HeldBackend) Screen() *types.ScreenRole[HeldHandle] { return nil }

func (*HeldBackend) Zooming() *types.ZoomRole[HeldHandle] { return nil }

func (*HeldBackend) Labeling() *types.LabelRole[HeldHandle] { return nil }

func (*HeldBackend) AgentNaming() *types.AgentNamingRole[HeldHandle] { return nil }

func (*HeldBackend) AgentStatus() *types.AgentStatusRole[HeldHandle] { return nil }

func (*HeldBackend) GroupHome() *types.GroupHomeRole[HeldHandle] { return nil }

func (*HeldBackend) GroupLayout() *types.GroupLayoutRole[HeldHandle] { return nil }

func (*HeldBackend) SpaceHome() *types.SpaceHomeRole[HeldHandle] { return nil }

// IsAvailable is false: a held agent is never chosen for a spawn, orchd starts held agents itself.
func (*HeldBackend) IsAvailable(context.Context) (bool, error) { return false, nil }

func (*HeldBackend) IsInsideSession() bool { return false }

// Spawn always fails: only orchd holds a PTY.
func (*HeldBackend) Spawn(_ context.Context, adapter types.AgentAdapter, _ types.BackendSpawnOpts) (HeldHandle, error) {
	return "", fmt.Errorf("cannot spawn a held %s agent here: only orchd holds a PTY, and it starts one when another host spawns on this one", adapter.Id)
}

// SharedHeldBackend is the shared held backend instance.
var SharedHeldBackend = NewHeldBackend()

// HeldKeyOf is the key a held agent runs under: its minted id, checked before anything starts.
func HeldKeyOf(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (string, error) {
	if opts.Key == nil || !shared.IsAgentId(*opts.Key) {
		quoted := "undefined"
		if opts.Key != nil {
			encoded, err := json.Marshal(*opts.Key)
			if err != nil {
				return "", err
			}
			quoted = string(encoded)
		}
		return "", fmt.Errorf("cannot hold a %s agent under %s: a held agent runs under its minted id", adapter.Id, quoted)
	}
	return *opts.Key, nil
}

// HeldCwd is the directory a held agent starts in.
func HeldCwd(opts types.BackendSpawnOpts) (string, error) {
	if opts.Cwd != nil {
		return *opts.Cwd, nil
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

// HeldLaunchEnv is the environment a held process starts with: orchd's own, plus the agent's launch variables.
func HeldLaunchEnv(opts types.BackendSpawnOpts, extra map[string]string) map[string]string {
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
	return authority.AgentLaunchEnv(opts, envPointers(heldEnvironmentStamp))
}

func launchedHere(ctx context.Context, pid int64) (backends.LaunchedAgent, error) {
	handle := strconv.FormatInt(pid, 10)
	running, err := heldProcess.Running(ctx, HeldHandle(handle))
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	process, err := localprocess.HostedHere(running.Pid, running.StartToken)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	return backends.LaunchedAgent{Handle: handle, Process: process}, nil
}

// RecordHeldAgent records a process orchd started for a new held agent, with its pid as the handle.
// A key the store already holds fails on the registration conflict.
func RecordHeldAgent(ctx context.Context, db *store.Store, adapter types.AgentAdapter, opts types.BackendSpawnOpts, key string, pid int64) (backends.LaunchedAgent, error) {
	launched, err := launchedHere(ctx, pid)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	now := float64(time.Now().UnixMilli())
	if _, err := registration.RegisterSpawnedAgent(ctx, db, backends.UnplacedRegistration(cwd, now, heldBackendID, string(adapter.Id), key, opts, launched)); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// RecordHeldProcess records a new process and handle for a held agent the store already holds.
func RecordHeldProcess(ctx context.Context, db *store.Store, opts types.BackendSpawnOpts, key string, pid int64) (backends.LaunchedAgent, error) {
	launched, err := launchedHere(ctx, pid)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	agent, err := processplace.PlaceHere(ctx, db, key)
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	now := time.Now().UnixMilli()
	if err := db.RecordProcess(ctx, agent, now, types.ProcessInstance{Pid: launched.Process.Pid, StartToken: launched.Process.StartToken}); err != nil {
		return backends.LaunchedAgent{}, err
	}
	if err := db.SetHandle(ctx, agent, now, launched.Handle); err != nil {
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}

// HeldRecording says whether a held process belongs to a new agent or to one the store already holds.
type HeldRecording string

const (
	HeldRecordingNewAgent      HeldRecording = "new-agent"
	HeldRecordingExistingAgent HeldRecording = "existing-agent"
)

// Valid reports whether the recording is one of the two.
func (v HeldRecording) Valid() bool {
	return v == HeldRecordingNewAgent || v == HeldRecordingExistingAgent
}

// RecordHeld records a held process the way recording says.
func RecordHeld(ctx context.Context, db *store.Store, recording HeldRecording, adapter types.AgentAdapter, opts types.BackendSpawnOpts, key string, pid int64) (backends.LaunchedAgent, error) {
	switch recording {
	case HeldRecordingNewAgent:
		return RecordHeldAgent(ctx, db, adapter, opts, key, pid)
	case HeldRecordingExistingAgent:
		return RecordHeldProcess(ctx, db, opts, key, pid)
	default:
		return backends.LaunchedAgent{}, fmt.Errorf("unknown held recording %s", string(recording))
	}
}

// StartHeldAgent starts one agent's interactive harness in a PTY the holder keeps, and records it
// in this orch dir's store with the PTY program as its process. By default the command runs
// through this host's shell, as a pane would run it; program runs another instead.
func StartHeldAgent(ctx context.Context, db *store.Store, holder types.PtyHolder, adapter types.AgentAdapter, opts types.BackendSpawnOpts, recording HeldRecording, program *HeldProgram) (backends.LaunchedAgent, error) {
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
	pid, err := holder.Start(ctx, key, types.HeldStartRequest{File: run.File, Args: run.Args, Cwd: cwd, Env: envPointers(HeldLaunchEnv(opts, nil))})
	if err != nil {
		return backends.LaunchedAgent{}, err
	}
	launched, err := RecordHeld(ctx, db, recording, adapter, opts, key, pid)
	if err != nil {
		// An agent orch cannot record is one nothing could reach or close.
		_ = holder.Kill(key)
		return backends.LaunchedAgent{}, err
	}
	return launched, nil
}
