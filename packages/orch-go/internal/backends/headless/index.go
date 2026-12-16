// Package headless ports packages/orch/src/backends/headless/index.ts: the backend for agents that
// run as detached processes, with no pane. A detached agent's process is its handle.
package headless

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const headlessBackendID = types.BackendIdHeadless

// pointerMap returns the values as the map of optional strings the launch environment takes.
func pointerMap(values map[string]string) map[string]*string {
	pointers := make(map[string]*string, len(values))
	for key, value := range values {
		held := value
		pointers[key] = &held
	}
	return pointers
}

func logDirectory(directory string) string {
	return filepath.Join(directory, "logs")
}

func safeKey(key string) bool {
	return len(key) > 0 && key != "." && key != ".." && !strings.Contains(key, "/") && !strings.Contains(key, "\\")
}

// headlessLogKey replaces every character outside A-Z a-z 0-9 _ . : - with an underscore, one
// underscore per UTF-16 code unit, as the TypeScript does.
func headlessLogKey(key string) string {
	var out strings.Builder
	for _, char := range key {
		switch {
		case char >= 'A' && char <= 'Z', char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '_', char == '.', char == ':', char == '-':
			out.WriteRune(char)
		case char > 0xFFFF:
			out.WriteString("__")
		default:
			out.WriteByte('_')
		}
	}
	return out.String()
}

func logFileName(key string) string {
	return headlessLogKey(key) + ".log"
}

// LogPathOf is the file an agent's log lives in under this orch dir: the one place a launch's log path is decided.
func LogPathOf(directory string, key string) string {
	return filepath.Join(logDirectory(directory), logFileName(key))
}

func makeHeadlessHandle(pid int64, key string, alive orchd.Optional[bool]) types.HeadlessHandle {
	return types.HeadlessHandle{PID: pid, Key: key, Alive: alive}
}

func parseHeadlessHandle(value string) *types.HeadlessHandle {
	var record struct {
		PID json.RawMessage `json:"pid"`
		Key json.RawMessage `json:"key"`
	}
	if err := json.Unmarshal([]byte(value), &record); err != nil || record.PID == nil || record.Key == nil {
		return nil
	}
	pid, err := strconv.ParseFloat(string(record.PID), 64)
	if err != nil {
		return nil
	}
	var key string
	if err := json.Unmarshal(record.Key, &key); err != nil {
		return nil
	}
	if !js.IsInteger(pid) || !safeKey(key) {
		return nil
	}
	handle := makeHeadlessHandle(int64(pid), key, orchd.Optional[bool]{})
	return &handle
}

// headlessPid is a detached agent's process: the handle itself.
func headlessPid(handle types.HeadlessHandle) orchd.Optional[int64] {
	return orchd.Some(handle.PID)
}

// headlessPidOfRecorded is the process of a handle in its recorded form, the serialized handle, so a
// caller reading the store hands back the string. It is absent when the string is no handle.
func headlessPidOfRecorded(recorded string) orchd.Optional[int64] {
	parsed := parseHeadlessHandle(recorded)
	if parsed == nil {
		return orchd.Optional[int64]{}
	}
	return headlessPid(*parsed)
}

// headlessBackend is the detached process backend. Dead entries stay observable in the agent store,
// while close can only signal a registered process with matching presence ownership.
type headlessBackend struct {
	records      *types.AgentRecords
	now          func() time.Time
	onExit       func(error)
	process      types.ProcessRole[types.HeadlessHandle]
	handleLookup types.HandleLookupRole[types.HeadlessHandle]
	logPruning   types.LogPruningRole
}

var _ types.Backend[types.HeadlessHandle] = (*headlessBackend)(nil)

// NewHeadlessBackend composes the headless backend on this operating system: records holds its
// agents, and onExit is told of every child exit.
func NewHeadlessBackend(records *types.AgentRecords, onExit func(error)) *headlessBackend {
	b := &headlessBackend{records: records, now: time.Now, onExit: onExit}
	b.process = backends.NewLocalProcessRole[types.HeadlessHandle](headlessPid, backends.SystemOS{})
	b.handleLookup = headlessHandleLookup{backend: b}
	b.logPruning = b.pruneLogFiles
	return b
}

// id is the backend's id.
func (b *headlessBackend) ID() types.BackendId { return headlessBackendID }

// Offers is the stdio a detached agent runs on: none.
func (b *headlessBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindNone}
}

// Install is what a headless agent needs installed: nothing.
func (b *headlessBackend) Install() types.Prerequisite { return types.Prerequisite{} }

// isAvailable reports that headless is a detached process; it needs no external binary.
func (b *headlessBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return true, nil
}

// isInsideSession reports that headless has no session concept; it is always usable.
func (b *headlessBackend) IsInsideSession() bool { return true }

// Process is the process role over the detached processes.
func (b *headlessBackend) Process() types.ProcessRole[types.HeadlessHandle] { return b.process }

// identity is nil: a detached agent is inside nothing, so there is no identity to report.
func (b *headlessBackend) Identity() *types.EnvironmentIdentityRole { return nil }

// HandleLookup is the one public address for the handle of a live detached agent. A detached handle
// carries the OS pid, which a relaunch replaces, so the recorded environment is its one source.
func (b *headlessBackend) HandleLookup() *types.HandleLookupRole[types.HeadlessHandle] {
	return &b.handleLookup
}

// LogPruning removes old headless logs.
func (b *headlessBackend) LogPruning() *types.LogPruningRole { return &b.logPruning }

// versionInfo is nil: a detached process has no plexer integration to version.
func (b *headlessBackend) versionInfo() *types.VersionRole { return nil }

// serverInfo is nil: a detached process has no plexer integration to version.
func (b *headlessBackend) serverInfo() *types.ServerInfoRole { return nil }

// Placement is nil: a detached agent is in no space.
func (b *headlessBackend) Placement() *types.PlacementRole[types.HeadlessHandle] { return nil }

// commandPlacement is nil: a detached process opens no place a person can look at.
func (b *headlessBackend) commandPlacement() *types.CommandPlacementRole[types.HeadlessHandle] {
	return nil
}

// placementInventory is nil: a detached agent is in no space, so `current` has no answer to give.
func (b *headlessBackend) placementInventory() *types.PlacementInventoryRole[types.HeadlessHandle] {
	return nil
}

// agentInput is nil: a detached agent takes no input.
func (b *headlessBackend) agentInput() *types.AgentInputRole[types.HeadlessHandle] { return nil }

// foreground is nil: a detached agent has no shell to read.
func (b *headlessBackend) Foreground() *types.ForegroundRole[types.HeadlessHandle] { return nil }

// relaunching is nil: its process is the harness itself and it takes no input, so nothing relaunches in place.
func (b *headlessBackend) relaunching() *types.RelaunchRole[types.HeadlessHandle] { return nil }

// screen is nil: a detached agent has no screen.
func (b *headlessBackend) screen() *types.ScreenRole[types.HeadlessHandle] { return nil }

// zooming is nil: a detached agent has no place to zoom.
func (b *headlessBackend) zooming() *types.ZoomRole[types.HeadlessHandle] { return nil }

// labeling is nil: a detached agent has no place to label.
func (b *headlessBackend) labeling() *types.LabelRole[types.HeadlessHandle] { return nil }

// agentNaming is nil: a detached agent has no place to name.
func (b *headlessBackend) agentNaming() *types.AgentNamingRole[types.HeadlessHandle] { return nil }

// groupHome is nil: a detached agent is in no group.
func (b *headlessBackend) groupHome() *types.GroupHomeRole[types.HeadlessHandle] { return nil }

// groupLayout is nil: a detached agent is in no group.
func (b *headlessBackend) groupLayout() *types.GroupLayoutRole[types.HeadlessHandle] { return nil }

// spaceHome is nil: a detached agent is in no space.
func (b *headlessBackend) spaceHome() *types.SpaceHomeRole[types.HeadlessHandle] { return nil }

// Spawn starts the agent and records it in this orch dir's store.
func (b *headlessBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (types.HeadlessHandle, error) {
	launched, err := b.launch(ctx, adapter, opts)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	hosted, err := processidentity.HostedHere(launched.process.Pid, launched.process.StartToken)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	recorded, err := orchjson.Stringify(launched.handle, false)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	now := float64(b.now().UnixMilli())
	input := backends.UnplacedRegistration(cwd, now, headlessBackendID, string(adapter.Id), launched.handle.Key, opts, backends.LaunchedAgent{Handle: recorded, Process: hosted})
	if b.records == nil {
		return types.HeadlessHandle{}, errors.New("headless spawn requires the agent records of orchd")
	}
	if err := b.records.RegisterSpawned(ctx, input); err != nil {
		return types.HeadlessHandle{}, err
	}
	return launched.handle, nil
}

// launchedHeadless is what one headless launch started: the handle of the agent and its process.
type launchedHeadless struct {
	handle  types.HeadlessHandle
	process types.LocalProcess
}

// environmentWith returns the process environment with the entries of extra set over it.
func environmentWith(extra map[string]string) []string {
	merged := map[string]string{}
	order := []string{}
	for _, entry := range os.Environ() {
		name, value, _ := strings.Cut(entry, "=")
		if _, seen := merged[name]; !seen {
			order = append(order, name)
		}
		merged[name] = value
	}
	for name, value := range extra {
		if _, seen := merged[name]; !seen {
			order = append(order, name)
		}
		merged[name] = value
	}
	env := make([]string, 0, len(order))
	for _, name := range order {
		env = append(env, name+"="+merged[name])
	}
	return env
}

// Launch starts the adapter's restricted worker command detached, redirecting output to a log,
// and records nothing: the caller records it, here or on the host that asked for it.
func (b *headlessBackend) launch(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (launched launchedHeadless, err error) {
	if err := ctx.Err(); err != nil {
		return launchedHeadless{}, err
	}
	directory := opts.OrchDir
	// The caller mints the serialized identity BEFORE launch (one key per agent)
	// and passes it via LAUNCH_ENV; the backend never mints a second one. The
	// OS pid is recorded separately (below) for close-time ownership checks; it is
	// not part of the identity handle.
	if !opts.Key.Set || !safeKey(opts.Key.Value) {
		return launchedHeadless{}, fmt.Errorf("headless spawn requires a caller-minted presence key (%s); got %s", orchd.LaunchEnv, keyText(opts.Key))
	}
	key := opts.Key.Value

	prompt, err := requireHeadlessPrompt(adapter, opts)
	if err != nil {
		return launchedHeadless{}, err
	}
	argv, err := chooseHeadlessArgv(adapter, prompt, opts)
	if err != nil {
		return launchedHeadless{}, err
	}

	if err := os.MkdirAll(logDirectory(string(directory)), 0o777); err != nil {
		return launchedHeadless{}, err
	}
	logPath := LogPathOf(string(directory), key)
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o666)
	if err != nil {
		return launchedHeadless{}, err
	}
	defer func() {
		if closeErr := logFile.Close(); err == nil {
			err = closeErr
		}
	}()

	cmd, err := b.startDetachedHeadless(argv, opts, buildHeadlessLaunchEnv(opts, key, logPath), logFile)
	if err != nil {
		return launchedHeadless{}, err
	}
	return b.adoptHeadlessChild(ctx, adapter, cmd, key)
}

// requireHeadlessPrompt returns the prompt a headless launch runs. A headless agent runs its prompt and
// exits, so work sent after launch arrives at a dead process: the prompt is the only way in, and a
// blank one is refused.
func requireHeadlessPrompt(adapter types.AgentAdapter, opts types.BackendSpawnOpts) (string, error) {
	prompt := ""
	if opts.Prompt.Set {
		prompt = opts.Prompt.Value
	}
	if strings.TrimSpace(prompt) == "" {
		return "", fmt.Errorf("cannot spawn a headless %s agent with no prompt: a headless agent runs its prompt and exits, so it has nothing to do", adapter.Id)
	}
	return prompt, nil
}

// chooseHeadlessArgv is the command a headless launch runs: the worker launch's restricted command when
// the adapter has one, else the harness's headless command.
func chooseHeadlessArgv(adapter types.AgentAdapter, prompt string, opts types.BackendSpawnOpts) ([]string, error) {
	adapterOpts := opts.HeadlessOpts()
	var argv []string
	if adapter.WorkerLaunch != nil {
		var err error
		if argv, err = adapter.WorkerLaunch.RestrictedHeadlessCmd(prompt, adapterOpts); err != nil {
			return nil, err
		}
	}
	if argv == nil && adapter.Harness != nil {
		var err error
		if argv, err = adapter.Harness.HeadlessCmd(prompt, adapterOpts); err != nil {
			return nil, err
		}
	}
	// The final argv entry is the initial prompt; the executable itself must always be non-empty.
	if len(argv) == 0 || argv[0] == "" {
		return nil, fmt.Errorf("adapter %s returned an invalid headless command", adapter.Id)
	}
	return argv, nil
}

// buildHeadlessLaunchEnv is the environment of a headless child: the launch environment for its key,
// with the log path and the environment stamp set over it.
func buildHeadlessLaunchEnv(opts types.BackendSpawnOpts, key string, logPath string) []string {
	// ORCH_AGENT_LOG mirrors the recorded log path (D3a) to the presence
	// writer running inside the child, so its own status.json can stamp
	// the same sessionPath as this backend's log.
	extra := map[string]*string{"ORCH_AGENT_LOG": &logPath}
	// A detached agent has no pane: no labels to read, no blocked signal to relay.
	stamp := pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false}))
	for name, value := range stamp {
		extra[name] = value
	}
	launchOpts := opts
	launchOpts.Key = orchd.Some(key)
	launchOpts.OrchDir = opts.OrchDir
	return environmentWith(placement.AgentLaunchEnv(launchOpts, extra))
}

// startDetachedHeadless starts argv as a detached child with its output on logFile and env as its
// environment. The child is not waited on for its result. Reaping it keeps it from lingering as a zombie,
// and its exit wakes the exit listener, which is the liveness pass in orchd.
func (b *headlessBackend) startDetachedHeadless(argv []string, opts types.BackendSpawnOpts, env []string, logFile *os.File) (*exec.Cmd, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}
	cmd.Env = env
	// stdin MUST reach EOF: a harness reads its prompt from an open
	// stdin and blocks there before starting a session, so it never registers.
	cmd.Stdin = nil
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	run.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		b.onExit(cmd.Wait())
	}()
	return cmd, nil
}

// adoptHeadlessChild is the handle of a started headless child and its process role.
func (b *headlessBackend) adoptHeadlessChild(ctx context.Context, adapter types.AgentAdapter, cmd *exec.Cmd, key string) (launchedHeadless, error) {
	pid := int64(cmd.Process.Pid)
	if pid == 0 {
		return launchedHeadless{}, fmt.Errorf("adapter %s did not provide a process id", adapter.Id)
	}
	handle := makeHeadlessHandle(pid, key, orchd.Optional[bool]{})
	running, err := b.process.Running(ctx, handle)
	if err != nil {
		return launchedHeadless{}, err
	}
	return launchedHeadless{handle: handle, process: running}, nil
}

// liveHandle is the agent's recorded handle with a fresh liveness result, while its process lives.
// Rule 11: the filter is the declared handle SHAPE, never a plexer id: a handle recorded
// under some other plexer does not parse here. Private: `HandleLookup` is the one public
// address for this (2.2).
func (b *headlessBackend) liveHandle(ctx context.Context, agent types.HereAgent) (*types.HeadlessHandle, error) {
	if b.records == nil {
		return nil, errors.New("headless handle lookup requires the agent records of orchd")
	}
	handleText, err := b.records.RecordedHandle(ctx, agent)
	if err != nil || !handleText.Set {
		return nil, err
	}
	recorded := parseHeadlessHandle(handleText.Value)
	if recorded == nil || recorded.Key != string(agent.ID) || !util.PIDAlive(int(recorded.PID)) {
		return nil, nil
	}
	handle := makeHeadlessHandle(recorded.PID, recorded.Key, orchd.Some(true))
	return &handle, nil
}

// headlessHandleLookup is the handle lookup role of the headless backend.
type headlessHandleLookup struct{ backend *headlessBackend }

// HandleFor is the recorded handle of a local agent while its process lives.
func (l headlessHandleLookup) HandleFor(ctx context.Context, agent types.HereAgent, orchDir types.OrchDir) (*types.HeadlessHandle, error) {
	return l.backend.liveHandle(ctx, agent)
}

// pruneLogFiles removes old headless logs, retaining every log belonging to a live presence.
func (b *headlessBackend) pruneLogFiles(ctx context.Context, cutoff time.Time, liveKeys []string, orchDir types.OrchDir, logger types.Logger) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	logsDir := logDirectory(string(orchDir))
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		return 0, nil
	}
	liveNames := map[string]bool{}
	for _, key := range liveKeys {
		liveNames[headlessLogKey(key)+".log"] = true
	}
	cutoffMs := float64(cutoff.UnixMilli())
	var removed int64
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".log") {
			continue
		}
		file := filepath.Join(logsDir, name)
		stat, err := os.Stat(file)
		if err != nil {
			continue
		}
		if !stat.Mode().IsRegular() || float64(stat.ModTime().UnixNano())/1e6 >= cutoffMs || liveNames[name] {
			continue
		}
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			logger.Warn("retention.sweep-failed", orchlog.Text("area", "logs"), orchlog.Text("file", file), orchlog.Text("error", err.Error()))
			continue
		}
		removed++
	}
	return removed, nil
}

// keyText is the key as JSON.stringify prints it in a message: its quoted form, or undefined when there is none.
func keyText(key orchd.Optional[string]) string {
	if !key.Set {
		return "undefined"
	}
	return js.Quote(key.Value)
}

// roles is each capability this backend has beyond spawning.
func (b *headlessBackend) Roles() types.BackendRoles[types.HeadlessHandle] {
	return types.BackendRoles[types.HeadlessHandle]{
		HandleLookup:       b.HandleLookup(),
		LogPruning:         b.LogPruning(),
		VersionInfo:        b.versionInfo(),
		ServerInfo:         b.serverInfo(),
		Placement:          b.Placement(),
		CommandPlacement:   b.commandPlacement(),
		PlacementInventory: b.placementInventory(),
		AgentInput:         b.agentInput(),
		Foreground:         b.Foreground(),
		Relaunching:        b.relaunching(),
		Screen:             b.screen(),
		Zooming:            b.zooming(),
		Labeling:           b.labeling(),
		AgentNaming:        b.agentNaming(),
		GroupHome:          b.groupHome(),
		GroupLayout:        b.groupLayout(),
		SpaceHome:          b.spaceHome(),
	}
}
