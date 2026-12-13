// Package headless ports packages/orch/src/backends/headless/index.ts: the backend for agents that
// run as detached processes, with no pane. A detached agent's process is its handle.
package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// headlessEnvironmentStamp is the environment stamp a detached agent is launched with. A detached
// agent has no pane: no labels to read, no blocked signal to relay.
var headlessEnvironmentStamp = pointerMap(session.EnvironmentStamp(session.EnvironmentRoles{Labels: false, BlockedEvent: nil}))

// HeadlessBackendDeps are the dependencies a HeadlessBackend is composed from. PidAlive and Killer
// are the injected process liveness check and signaler, primarily for hermetic tests; a nil one is
// the real one. OrchDir is the orch directory the backend reads presence for, nil when none is set.
// StoreFor opens the orch store of an orch directory. Now reads the clock.
type HeadlessBackendDeps struct {
	PidAlive func(pid int64) bool
	Killer   func(process types.LocalProcess, signal string) error
	OrchDir  *types.OrchDir
	StoreFor func(types.OrchDir) *store.Store
	Now      func() time.Time
}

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

func makeHeadlessHandle(pid int64, key string, alive *bool) types.HeadlessHandle {
	return types.HeadlessHandle{PID: pid, Key: key, Alive: alive}
}

// stringifyHandle serializes a handle the way the store records it: the pid, the key and, when set, alive.
func stringifyHandle(handle types.HeadlessHandle) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(handle); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

func parseHeadlessHandle(value string) *types.HeadlessHandle {
	var parsed any
	if err := json.Unmarshal([]byte(value), &parsed); err != nil {
		return nil
	}
	record, ok := parsed.(map[string]any)
	if !ok {
		return nil
	}
	pid, pidIsNumber := record["pid"].(float64)
	key, keyIsText := record["key"].(string)
	if !pidIsNumber || !keyIsText || math.IsInf(pid, 0) || math.IsNaN(pid) || math.Trunc(pid) != pid || math.Abs(pid) >= math.MaxInt64 || !safeKey(key) {
		return nil
	}
	handle := makeHeadlessHandle(int64(pid), key, nil)
	return &handle
}

// headlessPid is a detached agent's process: the handle itself.
func headlessPid(handle types.HeadlessHandle) *int64 {
	pid := handle.PID
	return &pid
}

// headlessPidOfRecorded is the process of a handle in its recorded form, the serialized handle, so a
// caller reading the store hands back the string. It is nil when the string is no handle.
func headlessPidOfRecorded(recorded string) *int64 {
	parsed := parseHeadlessHandle(recorded)
	if parsed == nil {
		return nil
	}
	return headlessPid(*parsed)
}

// HeadlessBackend is the detached process backend. Dead entries stay observable in the agent store,
// while close can only signal a registered process with matching presence ownership.
type HeadlessBackend struct {
	deps         HeadlessBackendDeps
	isPidAlive   func(pid int64) bool
	killer       func(process types.LocalProcess, signal string) error
	process      types.ProcessRole[types.HeadlessHandle]
	capture      types.CaptureRole
	handleLookup types.HandleLookupRole[types.HeadlessHandle]
	logPruning   types.LogPruningRole
}

var _ types.Backend[types.HeadlessHandle] = (*HeadlessBackend)(nil)

// NewHeadlessBackend composes the headless backend from its dependencies.
func NewHeadlessBackend(deps HeadlessBackendDeps) *HeadlessBackend {
	b := &HeadlessBackend{deps: deps}
	b.isPidAlive = deps.PidAlive
	if b.isPidAlive == nil {
		b.isPidAlive = func(pid int64) bool { return util.PIDAlive(int(pid)) }
	}
	b.killer = deps.Killer
	if b.killer == nil {
		b.killer = func(process types.LocalProcess, signal string) error {
			return backends.SignalOtherProcess(process, signal, nil)
		}
	}
	b.process = backends.NewLocalProcessRole[types.HeadlessHandle](headlessPid, backends.LocalProcessDeps{
		IsAlive: b.isPidAlive,
		Signal: func(process types.LocalProcess, signal string) error {
			if signal == "SIGTERM" {
				return b.killer(process, signal)
			}
			return backends.SignalOtherProcess(process, signal, nil)
		},
	})
	b.capture = presence.CreateBackendCaptureRole("headless", b.orchStore)
	b.handleLookup = headlessHandleLookup{backend: b}
	b.logPruning = headlessLogPruning{backend: b}
	return b
}

var (
	sharedHeadless     *HeadlessBackend
	sharedHeadlessOnce sync.Once
)

// DefaultHeadlessBackend is the shared headless backend instance for command wiring.
func DefaultHeadlessBackend() *HeadlessBackend {
	sharedHeadlessOnce.Do(func() { sharedHeadless = NewHeadlessBackend(HeadlessBackendDeps{}) })
	return sharedHeadless
}

// ID is the backend's id.
func (b *HeadlessBackend) ID() types.BackendId { return headlessBackendID }

// Offers is the stdio a detached agent runs on: none.
func (b *HeadlessBackend) Offers() []types.StdioKind {
	return []types.StdioKind{types.StdioKindNone}
}

// Install is what a headless agent needs installed: nothing.
func (b *HeadlessBackend) Install() types.Prerequisite { return types.Prerequisite{} }

// IsAvailable reports that headless is a detached process; it needs no external binary.
func (b *HeadlessBackend) IsAvailable(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return true, nil
}

// IsInsideSession reports that headless has no session concept; it is always usable.
func (b *HeadlessBackend) IsInsideSession() bool { return true }

// Process is the process role over the detached processes.
func (b *HeadlessBackend) Process() types.ProcessRole[types.HeadlessHandle] { return b.process }

// Capture is the presence capture role for detached agents.
func (b *HeadlessBackend) Capture() types.CaptureRole { return b.capture }

// Identity is nil: a detached agent is inside nothing, so there is no identity to report.
func (b *HeadlessBackend) Identity() *types.EnvironmentIdentityRole { return nil }

// HandleLookup is the one public address for the handle of a live detached agent. A detached handle
// carries the OS pid, which a relaunch replaces, so the recorded environment is its one source.
func (b *HeadlessBackend) HandleLookup() *types.HandleLookupRole[types.HeadlessHandle] {
	return &b.handleLookup
}

// LogPruning removes old headless logs.
func (b *HeadlessBackend) LogPruning() *types.LogPruningRole { return &b.logPruning }

// VersionInfo is nil: a detached process has no plexer integration to version.
func (b *HeadlessBackend) VersionInfo() *types.VersionRole { return nil }

// ServerInfo is nil: a detached process has no plexer integration to version.
func (b *HeadlessBackend) ServerInfo() *types.ServerInfoRole { return nil }

// Placement is nil: a detached agent is in no space.
func (b *HeadlessBackend) Placement() *types.PlacementRole[types.HeadlessHandle] { return nil }

// CommandPlacement is nil: a detached process opens no place a person can look at.
func (b *HeadlessBackend) CommandPlacement() *types.CommandPlacementRole[types.HeadlessHandle] {
	return nil
}

// PlacementInventory is nil: a detached agent is in no space, so `current` has no answer to give.
func (b *HeadlessBackend) PlacementInventory() *types.PlacementInventoryRole[types.HeadlessHandle] {
	return nil
}

// AgentInput is nil: a detached agent takes no input.
func (b *HeadlessBackend) AgentInput() *types.AgentInputRole[types.HeadlessHandle] { return nil }

// Foreground is nil: a detached agent has no shell to read.
func (b *HeadlessBackend) Foreground() *types.ForegroundRole[types.HeadlessHandle] { return nil }

// Relaunching is nil: its process is the harness itself and it takes no input, so nothing relaunches in place.
func (b *HeadlessBackend) Relaunching() *types.RelaunchRole[types.HeadlessHandle] { return nil }

// Screen is nil: a detached agent has no screen.
func (b *HeadlessBackend) Screen() *types.ScreenRole[types.HeadlessHandle] { return nil }

// Zooming is nil: a detached agent has no place to zoom.
func (b *HeadlessBackend) Zooming() *types.ZoomRole[types.HeadlessHandle] { return nil }

// Labeling is nil: a detached agent has no place to label.
func (b *HeadlessBackend) Labeling() *types.LabelRole[types.HeadlessHandle] { return nil }

// AgentNaming is nil: a detached agent has no place to name.
func (b *HeadlessBackend) AgentNaming() *types.AgentNamingRole[types.HeadlessHandle] { return nil }

// AgentStatus is nil: a detached agent has no place to wait on.
func (b *HeadlessBackend) AgentStatus() *types.AgentStatusRole[types.HeadlessHandle] { return nil }

// GroupHome is nil: a detached agent is in no group.
func (b *HeadlessBackend) GroupHome() *types.GroupHomeRole[types.HeadlessHandle] { return nil }

// GroupLayout is nil: a detached agent is in no group.
func (b *HeadlessBackend) GroupLayout() *types.GroupLayoutRole[types.HeadlessHandle] { return nil }

// SpaceHome is nil: a detached agent is in no space.
func (b *HeadlessBackend) SpaceHome() *types.SpaceHomeRole[types.HeadlessHandle] { return nil }

// orchStore is the orch store of the orch directory the backend was composed with, or nil when no
// orch directory is set.
func (b *HeadlessBackend) orchStore() *store.Store {
	if b.deps.OrchDir == nil || b.deps.StoreFor == nil {
		return nil
	}
	return b.deps.StoreFor(*b.deps.OrchDir)
}

func (b *HeadlessBackend) now() time.Time {
	if b.deps.Now != nil {
		return b.deps.Now()
	}
	return time.Now()
}

// Spawn starts the agent and records it in this orch dir's store.
func (b *HeadlessBackend) Spawn(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (types.HeadlessHandle, error) {
	launched, err := b.Launch(ctx, adapter, opts)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	hosted, err := localprocess.HostedHere(launched.Process.Pid, launched.Process.StartToken)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	recorded, err := stringifyHandle(launched.Handle)
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return types.HeadlessHandle{}, err
	}
	now := float64(b.now().UnixMilli())
	input := backends.UnplacedRegistration(cwd, now, headlessBackendID, string(adapter.Id), launched.Handle.Key, opts, backends.LaunchedAgent{Handle: recorded, Process: hosted})
	var db *store.Store
	if b.deps.StoreFor != nil {
		db = b.deps.StoreFor(opts.OrchDir)
	}
	if db == nil {
		return types.HeadlessHandle{}, fmt.Errorf("headless spawn requires the orch store of %s", opts.OrchDir)
	}
	if _, err := registration.RegisterSpawnedAgent(ctx, db, input); err != nil {
		return types.HeadlessHandle{}, err
	}
	return launched.Handle, nil
}

// LaunchedHeadless is what one headless launch started: the handle of the agent and its process.
type LaunchedHeadless struct {
	Handle  types.HeadlessHandle
	Process types.LocalProcess
}

// quoteKey is the key as JSON.stringify prints it in a message: its quoted form, or undefined when there is none.
func quoteKey(key *string) string {
	if key == nil {
		return "undefined"
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(*key); err != nil {
		return `""`
	}
	return strings.TrimSuffix(buffer.String(), "\n")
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
func (b *HeadlessBackend) Launch(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (LaunchedHeadless, error) {
	if err := ctx.Err(); err != nil {
		return LaunchedHeadless{}, err
	}
	directory := opts.OrchDir
	// The caller mints the serialized identity BEFORE launch (one key per agent)
	// and passes it via LAUNCH_ENV; the backend never mints a second one. The
	// OS pid is recorded separately (below) for close-time ownership checks; it is
	// not part of the identity handle.
	if opts.Key == nil || !safeKey(*opts.Key) {
		return LaunchedHeadless{}, fmt.Errorf("headless spawn requires a caller-minted presence key (%s); got %s", orchd.LaunchEnv, quoteKey(opts.Key))
	}
	key := *opts.Key

	adapterOpts := types.SpawnOpts{
		Key:             &key,
		Cwd:             opts.Cwd,
		Model:           opts.Model,
		Thinking:        opts.Thinking,
		PreferredModels: opts.PreferredModels,
		OrchDir:         &directory,
		Env:             opts.Env,
		Tools:           opts.Tools,
		Workers:         opts.Workers,
	}
	// A headless agent runs its prompt and exits, so work sent after launch
	// arrives at a dead process: the prompt is the only way in.
	prompt := ""
	if opts.Prompt != nil {
		prompt = *opts.Prompt
	}
	if strings.TrimSpace(prompt) == "" {
		return LaunchedHeadless{}, fmt.Errorf("cannot spawn a headless %s agent with no prompt: a headless agent runs its prompt and exits, so it has nothing to do", adapter.Id)
	}
	var argv []string
	if adapter.WorkerLaunch != nil {
		argv = adapter.WorkerLaunch.RestrictedHeadlessCmd(prompt, adapterOpts)
	}
	if argv == nil && adapter.Harness != nil {
		argv = adapter.Harness.HeadlessCmd(prompt, adapterOpts)
	}
	// The final argv entry is the initial prompt; the executable itself must always be non-empty.
	if len(argv) == 0 || argv[0] == "" {
		return LaunchedHeadless{}, fmt.Errorf("adapter %s returned an invalid headless command", adapter.Id)
	}

	if err := os.MkdirAll(logDirectory(string(directory)), 0o777); err != nil {
		return LaunchedHeadless{}, err
	}
	logPath := LogPathOf(string(directory), key)
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o666)
	if err != nil {
		return LaunchedHeadless{}, err
	}
	defer logFile.Close()

	// ORCH_AGENT_LOG mirrors the recorded log path (D3a) to the presence
	// writer running inside the child, so its own status.json can stamp
	// the same sessionPath as this backend's log.
	extra := map[string]*string{"ORCH_AGENT_LOG": &logPath}
	for name, value := range headlessEnvironmentStamp {
		extra[name] = value
	}
	launchOpts := opts
	launchOpts.Key = &key
	launchOpts.OrchDir = directory
	cmd := exec.Command(argv[0], argv[1:]...)
	if opts.Cwd != nil {
		cmd.Dir = *opts.Cwd
	}
	cmd.Env = environmentWith(authority.AgentLaunchEnv(launchOpts, extra))
	// stdin MUST reach EOF: a harness reads its prompt from an open
	// stdin and blocks there before starting a session, so it never registers.
	cmd.Stdin = nil
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return LaunchedHeadless{}, err
	}
	// The child is not waited on for its result; reaping it keeps it from lingering as a zombie.
	go func() { _ = cmd.Wait() }()

	pid := int64(cmd.Process.Pid)
	if pid == 0 {
		return LaunchedHeadless{}, fmt.Errorf("adapter %s did not provide a process id", adapter.Id)
	}
	handle := makeHeadlessHandle(pid, key, nil)
	running, err := b.process.Running(ctx, handle)
	if err != nil {
		return LaunchedHeadless{}, err
	}
	return LaunchedHeadless{Handle: handle, Process: running}, nil
}

// liveHandle is the agent's recorded handle with a fresh liveness result, while its process lives.
// Rule 11: the filter is the declared handle SHAPE, never a plexer id: a handle recorded
// under some other plexer does not parse here. Private: `HandleLookup` is the one public
// address for this (2.2).
func (b *HeadlessBackend) liveHandle(ctx context.Context, agent types.HereAgent, orchDir types.OrchDir) (*types.HeadlessHandle, error) {
	var db *store.Store
	if b.deps.StoreFor != nil {
		db = b.deps.StoreFor(orchDir)
	}
	if db == nil {
		return nil, fmt.Errorf("headless handle lookup requires the orch store of %s", orchDir)
	}
	pane, err := db.PaneOf(ctx, agent)
	if err != nil {
		return nil, err
	}
	if pane.Handle == nil {
		return nil, nil
	}
	recorded := parseHeadlessHandle(*pane.Handle)
	if recorded == nil || recorded.Key != string(agent.ID) || !b.isPidAlive(recorded.PID) {
		return nil, nil
	}
	alive := true
	handle := makeHeadlessHandle(recorded.PID, recorded.Key, &alive)
	return &handle, nil
}

// headlessHandleLookup is the handle lookup role of the headless backend.
type headlessHandleLookup struct{ backend *HeadlessBackend }

// HandleFor is the recorded handle of a local agent while its process lives.
func (l headlessHandleLookup) HandleFor(ctx context.Context, agent types.HereAgent, orchDir types.OrchDir) (*types.HeadlessHandle, error) {
	return l.backend.liveHandle(ctx, agent, orchDir)
}

// headlessLogPruning is the log pruning role of the headless backend.
type headlessLogPruning struct{ backend *HeadlessBackend }

// Prune removes old headless logs, retaining every log belonging to a live presence.
func (p headlessLogPruning) Prune(ctx context.Context, cutoff time.Time, liveKeys []string, orchDir types.OrchDir, logger types.Logger) (int64, error) {
	return p.backend.pruneLogFiles(ctx, cutoff, liveKeys, orchDir, logger)
}

// logText is a string as a log field holds it.
func logText(text string) types.LogValue {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(text); err != nil {
		return types.LogValue(`""`)
	}
	return types.LogValue(bytes.TrimSuffix(buffer.Bytes(), []byte("\n")))
}

// pruneLogFiles removes old headless logs, retaining every log belonging to a live presence.
func (b *HeadlessBackend) pruneLogFiles(ctx context.Context, cutoff time.Time, liveKeys []string, orchDir types.OrchDir, logger types.Logger) (int64, error) {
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
			logger.Warn("retention.sweep-failed", map[string]types.LogValue{"area": logText("logs"), "file": logText(file), "error": logText(util.ErrorMessage(err))}, nil)
			continue
		}
		removed++
	}
	return removed, nil
}
