package doctor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	orchsettings "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// runnerQuoted writes a string as JSON.stringify does: quoted, with no HTML escaping.
func runnerQuoted(value string) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return `""`
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func runnerFailure(id string, label string, detail string) types.CheckResult {
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: detail}
}

// isolated runs one check and turns an error it returns, or a panic it raises, into the check's own failure.
func isolated(id string, label string, check func() (types.CheckResult, error)) (result types.CheckResult) {
	defer func() {
		if thrown := recover(); thrown != nil {
			result = runnerFailure(id, label, util.ErrorMessage(thrown))
		}
	}()
	found, err := check()
	if err != nil {
		return runnerFailure(id, label, util.ErrorMessage(err))
	}
	return found
}

// runnerPlain is a check that cannot fail.
func runnerPlain(check func() types.CheckResult) func() (types.CheckResult, error) {
	return func() (types.CheckResult, error) { return check(), nil }
}

// settingsDependent runs a check that needs settings.json readable: a file with unreadable keys skips it.
func settingsDependent(orchDir types.OrchDir, current *types.OrchSettings, id string, label string, check func(current *types.OrchSettings) (types.CheckResult, error)) types.CheckResult {
	defects, err := orchsettings.SettingsDefects(string(orchsettings.SettingsPath(string(orchDir))))
	if err != nil {
		return runnerFailure(id, label, util.ErrorMessage(err))
	}
	if len(defects) > 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusSkip, Detail: "settings.json has " + strconv.Itoa(len(defects)) + " unreadable key(s); fix: orch settings"}
	}
	return isolated(id, label, func() (types.CheckResult, error) { return check(current) })
}

// installSettingsOf is the part of the settings the install file holds.
func installSettingsOf(current types.OrchSettings) types.InstallSettings {
	return types.InstallSettings{
		Runtime: current.Runtime, Enabled: current.Enabled,
		Fleet: types.InstallSettingsFleet{
			MaxAgentsTotal: current.Fleet.MaxAgentsTotal, MaxAgentsPerSpace: current.Fleet.MaxAgentsPerSpace,
			MinFreeMemoryMB: current.Fleet.MinFreeMemoryMB, CrossSpace: current.Fleet.CrossSpace,
		},
		Mail: current.Mail, Queue: current.Queue, Retention: current.Retention, Logging: current.Logging,
		Timeouts: current.Timeouts, Servers: current.Servers, Notify: current.Notify, Notification: current.Notification,
		Agents: current.Agents, DeniedCommands: current.DeniedCommands, SettingsFile: current.SettingsFile,
		Project: current.Project, Hosts: current.Hosts, Links: current.Links, Spaces: current.Spaces,
		Daemon: current.Daemon, Pty: current.Pty, Attach: current.Attach, Doctor: current.Doctor,
		Grants: current.Grants, Update: current.Update, Tiling: current.Tiling, Counts: current.Counts,
		Monitor: current.Monitor, MonitorTool: current.MonitorTool, GatedCommands: current.GatedCommands,
		Questions: current.Questions, Skills: current.Skills,
	}
}

// driverProbe asks an adapter's server who it is.
type driverProbe struct {
	driver types.HeldSessionDriver
}

func (p driverProbe) Probe(ctx context.Context, session any) (BindingIdentity, error) {
	open, ok := session.(types.SessionOpenContext)
	if !ok {
		return BindingIdentity{}, fmt.Errorf("a server probe needs the context orchd opens a session in")
	}
	identity, err := p.driver.Probe(ctx, open)
	if err != nil {
		return BindingIdentity{}, err
	}
	name, version := identity.Name, identity.Version
	return BindingIdentity{Name: &name, Version: &version}, nil
}

// DoctorAdaptersOf is the adapter facts the binary checks consume.
func DoctorAdaptersOf(resolved []types.AgentAdapter) []DoctorAdapter {
	doctors := make([]DoctorAdapter, 0, len(resolved))
	for _, adapter := range resolved {
		doctor := DoctorAdapter{ID: string(adapter.Id)}
		if adapter.Acp != nil {
			doctor.Binding = &BindingDefinition{Argv: adapter.Acp.Argv(types.SpawnOpts{}), Value: adapter.Acp}
		}
		if adapter.Server != nil {
			doctor.Server = driverProbe{driver: adapter.Server}
		}
		doctors = append(doctors, doctor)
	}
	return doctors
}

// checkLiveFleetPairs validates every distinct live adapter/backend composition independently.
func checkLiveFleetPairs(ctx context.Context, orchDir types.OrchDir, db *store.Store, packageRoot string, current types.OrchSettings, logger types.Logger) ([]types.CheckResult, error) {
	held, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return nil, err
	}
	// The map holds no order of its own, so the presence is read in key order.
	keys := make([]string, 0, len(held))
	for key := range held {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	type pairKey struct{ adapter, backend string }
	seen := map[pairKey]struct{}{}
	pairs := make([]pairKey, 0)
	for _, key := range keys {
		entry := held[key]
		if entry.Liveness != "alive" {
			continue
		}
		view, err := db.AgentView(ctx, entry.Key)
		if err != nil {
			return nil, err
		}
		if view == nil {
			continue
		}
		adapter := view.HarnessId
		// An operator shell is an agent with no adapter behind it; there is no shim to check.
		if adapter == launch.OperatorHarnessId {
			continue
		}
		backend := ""
		if view.Environment.Plexer != nil {
			backend = *view.Environment.Plexer
		}
		pair := pairKey{adapter: adapter, backend: backend}
		if _, known := seen[pair]; adapter != "" && backend != "" && !known {
			seen[pair] = struct{}{}
			pairs = append(pairs, pair)
		}
	}
	results := make([]types.CheckResult, len(pairs))
	var wait sync.WaitGroup
	for index, pair := range pairs {
		wait.Add(1)
		go func(index int, pair pairKey) {
			defer wait.Done()
			results[index] = checkLivePair(orchDir, db, packageRoot, current, logger, pair.adapter, pair.backend)
		}(index, pair)
	}
	wait.Wait()
	return results, nil
}

func checkLivePair(orchDir types.OrchDir, db *store.Store, packageRoot string, current types.OrchSettings, logger types.Logger, adapterID string, backendID string) types.CheckResult {
	id := "fleet-pair-" + adapterID + "-" + backendID
	label := adapterID + " + " + backendID + " live pair"
	adapter, err := adapters.ResolveAdapter(adapterID, packageRoot, db)
	if err != nil {
		return runnerFailure(id, label, util.ErrorMessage(err))
	}
	if _, found := registry.GetBackend(backendID); !found {
		return runnerFailure(id, label, "unknown backend "+runnerQuoted(backendID))
	}
	diagnosis := types.CheckResult{ID: "shim-" + adapterID, Label: adapterID + " integration", Status: types.CheckStatusSkip, Detail: adapterID + " declares no integration shim"}
	if adapter.Shim != nil {
		diagnosis, err = adapter.Shim.DiagnoseShim(orchDir, current, logger)
		if err != nil {
			return runnerFailure(id, label, util.ErrorMessage(err))
		}
	}
	diagnosis.ID, diagnosis.Label = id, label
	diagnosis.Detail = adapterID + "/" + backendID + ": " + diagnosis.Detail
	return diagnosis
}

// DoctorContext is what orchd runs doctor with: its own services, and the transport its server answers on.
type DoctorContext struct {
	OrchDir types.OrchDir
	Logger  types.Logger
	Models  types.ModelCatalogue
	// Project is the project directory doctor checks the project file of: the asking CLI's.
	Project string
	Socket  *string
	// Pipes starts each installed ACP binding to ask who it is, and Binding asks it.
	Pipes   types.PipesProvider
	Binding BindingProbe
	// Client asks the registry which orch release is out.
	Client *http.Client
	// Store is the store doctor reads.
	Store *store.Store
	// Getenv, HostOS, TempDir and Home are what doctor reads of the machine.
	Getenv  func(string) string
	HostOS  string
	TempDir string
	Home    string
	// Alive says whether a process is alive.
	Alive func(pid int64) bool
	// Lookup finds an executable on PATH.
	Lookup func(name string) *string
	// Runner starts the processes the checks run.
	Runner run.Runner
	// PackageRoot is the root of the orch package, BundlePath the bundle the extensions build from, and
	// CommandNames the commands the help docs must cover.
	PackageRoot  string
	BundlePath   string
	CommandNames []string
	// Installed is the manifest of the installed orch.
	Installed util.PackageManifest
	// Observations and Running say which runtime orch runs under.
	Observations types.RuntimeObservations
	Running      orchd.OrchRuntime
	// Now reads the clock.
	Now func() time.Time
}

// doctorSettings are the settings doctor derives its provider checks from. An absent or malformed file reads
// as none: CheckSettingsFile reports it, and doctor never refuses to run for want of configuration.
type doctorSettings struct {
	settings *types.OrchSettings
	// projectFile is the asking CLI's project file over the install's, for the checks project overrides apply to.
	projectFile       *types.ProjectSettings
	enabledAdapters   []types.AdapterId
	enabledBackends   []string
	configuredBackend *string
}

func readDoctorSettings(orchDir types.OrchDir, project string) (doctorSettings, error) {
	install := orchsettings.FileSettingsManager(orchDir)
	current, err := install.CurrentOrNull()
	if err != nil || current == nil {
		return doctorSettings{enabledAdapters: []types.AdapterId{}, enabledBackends: []string{}}, nil
	}
	projectFile, err := orchsettings.ProjectSettings(project, install, nil)
	if err != nil {
		return doctorSettings{}, err
	}
	backends := make([]string, 0, len(current.Enabled.Backends))
	for _, backend := range current.Enabled.Backends {
		backends = append(backends, string(backend))
	}
	var configured *string
	if current.Defaults.Backend != nil {
		backend := string(*current.Defaults.Backend)
		configured = &backend
	}
	return doctorSettings{settings: current, projectFile: &projectFile, enabledAdapters: current.Enabled.Adapters, enabledBackends: backends, configuredBackend: configured}, nil
}

// startTasks runs each task in its own goroutine and returns the slice its results fill, in task order.
func startTasks(wait *sync.WaitGroup, tasks []func() types.CheckResult) []types.CheckResult {
	results := make([]types.CheckResult, len(tasks))
	for index, task := range tasks {
		wait.Add(1)
		go func(index int, task func() types.CheckResult) {
			defer wait.Done()
			results[index] = task()
		}(index, task)
	}
	return results
}

// RunDoctor runs every check and returns their results in the order doctor reports them.
func RunDoctor(ctx context.Context, services DoctorContext) ([]types.CheckResult, error) {
	orchDir, logger, db := services.OrchDir, services.Logger, services.Store
	read, err := readDoctorSettings(orchDir, services.Project)
	if err != nil {
		return nil, err
	}
	current, projectFile := read.settings, read.projectFile
	enabledIDs := make([]string, 0, len(read.enabledAdapters))
	for _, id := range read.enabledAdapters {
		enabledIDs = append(enabledIDs, string(id))
	}
	bins := BinaryStatus(enabledIDs, services.Lookup)
	merged := current
	if projectFile != nil {
		merged = &projectFile.Settings
	}
	now := func() time.Time { return services.Now() }

	head := []func() types.CheckResult{
		func() types.CheckResult {
			return isolated("bins", "Required binaries", runnerPlain(func() types.CheckResult { return CheckBins(bins, enabledIDs) }))
		},
		func() types.CheckResult {
			return isolated("orch-install", "One orch install", runnerPlain(func() types.CheckResult {
				return CheckSingleInstall(OrchInstalls(util.BinaryPaths(services.Getenv, "orch", services.HostOS)))
			}))
		},
	}
	for _, adapterID := range enabledIDs {
		id := adapterID
		head = append(head,
			func() types.CheckResult {
				return isolated("bin-"+id, id+" binary", runnerPlain(func() types.CheckResult {
					if bins[id] {
						return types.CheckResult{ID: "bin-" + id, Label: id + " binary", Status: types.CheckStatusOk, Detail: id + " is on PATH"}
					}
					return runnerFailure("bin-"+id, id+" binary", id+" is not on PATH")
				}))
			},
			func() types.CheckResult {
				return isolated("shim-"+id, id+" integration", func() (types.CheckResult, error) {
					adapter, err := adapters.ResolveAdapter(id, services.PackageRoot, db)
					if err != nil {
						return types.CheckResult{}, err
					}
					if adapter.Shim != nil && current != nil {
						return adapter.Shim.DiagnoseShim(orchDir, *current, logger)
					}
					return types.CheckResult{ID: "shim-" + id, Label: id + " integration", Status: types.CheckStatusSkip, Detail: id + " declares no integration shim"}, nil
				})
			},
			func() types.CheckResult {
				return isolated("models-"+id, id+" models", func() (types.CheckResult, error) {
					return CheckHarnessModels(current, types.AdapterId(id), services.Models, services.PackageRoot, db)
				})
			},
		)
	}
	var wait sync.WaitGroup
	headResults := startTasks(&wait, head)

	var bindingChecks, serverChecks, livePairs []types.CheckResult
	var bindingErr error
	if current != nil {
		resolved := make([]types.AgentAdapter, 0, len(read.enabledAdapters))
		for _, id := range read.enabledAdapters {
			adapter, err := adapters.ResolveAdapter(string(id), services.PackageRoot, db)
			if err != nil {
				wait.Wait()
				return nil, err
			}
			resolved = append(resolved, adapter)
		}
		doctors := DoctorAdaptersOf(resolved)
		wait.Add(3)
		go func() {
			defer wait.Done()
			bindingChecks, bindingErr = CheckBindingAnswers(ctx, doctors, services.Binding, current.Timeouts.ACPProbeMS, services.Lookup)
		}()
		go func() {
			defer wait.Done()
			serverChecks = CheckServerAnswers(ctx, doctors, types.SessionOpenContext{Logger: logger, Settings: installSettingsOf(*current), Pipes: services.Pipes})
		}()
		go func() {
			defer wait.Done()
			// Pair discovery is supplemental; a broken presence root must not prevent
			// the independent doctor checks from running and reporting their own result.
			if pairs, err := checkLiveFleetPairs(ctx, orchDir, db, services.PackageRoot, *current, logger); err == nil {
				livePairs = pairs
			}
		}()
	}

	var tail []func() types.CheckResult
	add := func(id string, label string, check func() (types.CheckResult, error)) {
		tail = append(tail, func() types.CheckResult { return isolated(id, label, check) })
	}
	addSettingsDependent := func(settings *types.OrchSettings, id string, label string, check func(current *types.OrchSettings) (types.CheckResult, error)) {
		tail = append(tail, func() types.CheckResult { return settingsDependent(orchDir, settings, id, label, check) })
	}
	add("backend-environments", "Backend environments", runnerPlain(func() types.CheckResult {
		return DescribeBackendEnvironments(ctx, read.enabledBackends, read.configuredBackend)
	}))
	add("backend-versions", "Backend versions", runnerPlain(func() types.CheckResult { return CheckBackendVersions(ctx) }))
	add("declared-vs-reality", "Declared vs reality", func() (types.CheckResult, error) {
		return CheckDeclaredVsReality(ctx, orchDir, db, nil)
	})
	add("malformed-presence", "Malformed presence records", func() (types.CheckResult, error) { return CheckMalformedPresenceRecords(orchDir) })
	add("dead-agents", "Dead agent rows", func() (types.CheckResult, error) { return CheckDeadAgents(ctx, db, now()) })
	add("store", "Store", runnerPlain(func() types.CheckResult { return CheckStore(string(orchDir)) }))
	add("unscoped-tasks", "Unscoped queue tasks", runnerPlain(func() types.CheckResult { return CheckUnscopedTasks(ctx, db, now()) }))
	add("unrunnable-tasks", "Unrunnable queue tasks", func() (types.CheckResult, error) { return CheckUnrunnableTasks(ctx, db, now()) })
	add("extension-staleness", "Extension staleness", func() (types.CheckResult, error) {
		return CheckExtensionStaleness(ctx, orchDir, db, services.PackageRoot, services.BundlePath)
	})
	add("help-docs", "Help docs", runnerPlain(func() types.CheckResult { return CheckHelpDocs(services.PackageRoot, services.CommandNames) }))
	add("settings", "Settings validity", runnerPlain(func() types.CheckResult { return CheckSettingsFile(ctx, orchDir) }))
	add("project-settings", "Project settings", runnerPlain(func() types.CheckResult { return CheckProjectSettings(ctx, projectFile) }))
	add("runtime", "Declared runtime", runnerPlain(func() types.CheckResult {
		if current == nil {
			return types.CheckResult{ID: "runtime", Label: "Declared runtime", Status: types.CheckStatusSkip, Detail: "settings unavailable"}
		}
		return CheckRuntime(*current, services.Observations, services.Getenv, services.Running)
	}))
	addSettingsDependent(current, "skill-links", "Skill links", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckSkillLinks(settings, services.PackageRoot, services.Getenv), nil
	})
	addSettingsDependent(current, "spawn-limits", "Spawn limits", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckSpawnLimits(ctx, settings), nil
	})
	addSettingsDependent(current, "provenance-depth", "Provenance depth", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckProvenanceDepth(ctx, db, settings)
	})
	addSettingsDependent(current, "unclaimed-agents", "Unclaimed agents", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckUnclaimedAgents(ctx, db, settings, float64(now().UnixMilli()))
	})
	addSettingsDependent(merged, "command-locks", "Command locks", func(settings *types.OrchSettings) (types.CheckResult, error) {
		var unresolved error
		result := CheckCommandLocks(ctx, settings, func(id string) bool {
			adapter, err := adapters.ResolveAdapter(id, services.PackageRoot, db)
			if err != nil {
				unresolved = err
				return false
			}
			return adapter.CommandGate
		})
		return result, unresolved
	})
	addSettingsDependent(current, "grant-signing", "Grant signing", func(settings *types.OrchSettings) (types.CheckResult, error) {
		var grants *types.GrantSettings
		if settings != nil {
			grants = &settings.Grants
		}
		nowMs := func() float64 { return float64(now().UnixMilli()) }
		return CheckGrantSigning(ctx, orchDir, grants, db, nowMs, services.Getenv, os.Environ(), services.PackageRoot, runtime.GOOS, runtime.GOARCH, services.Runner), nil
	})
	addSettingsDependent(current, "orch-release", "orch release", func(settings *types.OrchSettings) (types.CheckResult, error) {
		var update *types.UpdateSettings
		if settings != nil {
			update = &settings.Update
		}
		return CheckOrchRelease(ctx, update, services.Installed, services.Client), nil
	})
	add("notifications", "Desktop notifications", runnerPlain(func() types.CheckResult { return CheckNotifications(bins) }))
	addSettingsDependent(current, "notify-sinks", "Notification sinks", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckNotifySinks(settings, bins), nil
	})
	add("notifiers", "Notifiers", func() (types.CheckResult, error) { return CheckNotifiers(ctx, orchDir, current, logger) })
	add("orchdir-location", "ORCH_DIR location", runnerPlain(func() types.CheckResult { return CheckOrchDirLocation(ctx, services.Getenv, orchDir) }))
	add("orchd-registration", "orchd registration", runnerPlain(func() types.CheckResult {
		return CheckDaemonRegistration(services.Getenv, services.HostOS, services.TempDir, services.Home, services.Alive)
	}))
	add("orchd", "orchd presence", runnerPlain(func() types.CheckResult { return CheckDaemonPresence(orchDir, services.Alive) }))
	add("orchd-staleness", "orchd code", runnerPlain(func() types.CheckResult {
		return CheckDaemonStaleness(orchDir, util.OrchEntrypoint(services.PackageRoot), services.Alive)
	}))
	add("orchd-lock", "orchd lock", runnerPlain(func() types.CheckResult { return CheckDaemonLock(orchDir, services.Alive) }))
	add("orchd-socket", "orchd socket", runnerPlain(func() types.CheckResult { return CheckDaemonSocket(services.Socket, int64(os.Getpid())) }))
	add("os-executors", "OS-side executors", runnerPlain(func() types.CheckResult {
		return CheckOsExecutors(services.Getenv, services.HostOS, services.TempDir, services.Home, services.Alive)
	}))
	addSettingsDependent(merged, "worktree-gitignore", "Worktree gitignore", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckWorktreeGitignore(ctx, services.Getenv, settings, services.Project, services.Runner)
	})
	addSettingsDependent(current, "worktree-provider", "Worktree provider", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return CheckWorktreeProvider(ctx, services.Getenv, settings, services.Runner)
	})
	tailResults := startTasks(&wait, tail)
	wait.Wait()
	if bindingErr != nil {
		return nil, bindingErr
	}

	results := append([]types.CheckResult{}, headResults...)
	results = append(results, bindingChecks...)
	results = append(results, serverChecks...)
	results = append(results, livePairs...)
	return append(results, tailResults...), nil
}

// FixesApplied is what ApplyFixes did: the description of each fix it applied, in order.
type FixesApplied struct {
	Applied []string `json:"applied"`
}

// ApplyFixes applies the fix of every result that offers one.
func ApplyFixes(results []types.CheckResult) (FixesApplied, error) {
	applied := []string{}
	for _, result := range results {
		if result.Fix == nil {
			continue
		}
		if result.Fix.Apply != nil {
			if err := result.Fix.Apply(); err != nil {
				return FixesApplied{Applied: applied}, err
			}
		}
		applied = append(applied, result.Fix.Description)
	}
	return FixesApplied{Applied: applied}, nil
}

// SettledFixes is where ApplyFixesUntilSettled ended: the last results, and every fix it applied.
type SettledFixes struct {
	Results []types.CheckResult `json:"results"`
	Applied []string            `json:"applied"`
}

// ApplyFixesUntilSettled applies every safe fix, then each fix the last round uncovered: a repaired
// settings.json turns on the checks that need it. It stops at a round with no check it has not already fixed.
func ApplyFixesUntilSettled(initial []types.CheckResult, rerun func() ([]types.CheckResult, error)) (SettledFixes, error) {
	results := initial
	fixed := map[string]struct{}{}
	applied := []string{}
	for {
		fresh := make([]types.CheckResult, 0)
		for _, result := range results {
			_, already := fixed[result.ID]
			if result.Fix != nil && !(result.Fix.Destructive != nil && *result.Fix.Destructive) && !already {
				fresh = append(fresh, result)
			}
		}
		if len(fresh) == 0 {
			return SettledFixes{Results: results, Applied: applied}, nil
		}
		for _, result := range fresh {
			fixed[result.ID] = struct{}{}
		}
		round, err := ApplyFixes(fresh)
		applied = append(applied, round.Applied...)
		if err != nil {
			return SettledFixes{Results: results, Applied: applied}, err
		}
		results, err = rerun()
		if err != nil {
			return SettledFixes{Results: results, Applied: applied}, err
		}
	}
}

// runnerLogValue is a log field's value.
func runnerLogValue(value any) types.LogValue {
	raw, err := json.Marshal(value)
	if err != nil {
		raw = []byte("null")
	}
	return types.LogValue(raw)
}

// RefreshStaleShims redeploys the stale integration shim of the harnesses a command actually touches.
// Cheap when current (a live symlink resolves with two stats), so spawn and reload
// run it first: a freshly updated orch must never launch agents on the last
// version's bridge. `harnesses` is required and never widened to "every enabled
// adapter": reloading one harness's agent has no business rewriting another harness's hooks.
func RefreshStaleShims(orchDir types.OrchDir, logger types.Logger, harnesses []string, current *types.OrchSettings, packageRoot string, db *store.Store) []string {
	refreshed := []string{}
	if current == nil {
		return refreshed
	}
	for _, adapterID := range current.Enabled.Adapters {
		id := string(adapterID)
		wanted := false
		for _, harness := range harnesses {
			if harness == id {
				wanted = true
				break
			}
		}
		if !wanted {
			continue
		}
		if err := refreshShim(orchDir, logger, id, *current, packageRoot, db, &refreshed); err != nil {
			// A broken shim diagnosis warns; it never blocks the command that asked.
			message := util.ErrorMessage(err)
			logger.Warn("doctor.shim-refresh-failed", map[string]types.LogValue{"adapter": runnerLogValue(id), "error": runnerLogValue(message)}, nil)
			fmt.Fprintf(os.Stdout, "warning: %s integration refresh failed: %s\n", id, message)
		}
	}
	return refreshed
}

// refreshShim redeploys one harness's shim when its diagnosis names a safe fix.
func refreshShim(orchDir types.OrchDir, logger types.Logger, id string, current types.OrchSettings, packageRoot string, db *store.Store, refreshed *[]string) error {
	adapter, err := adapters.ResolveAdapter(id, packageRoot, db)
	if err != nil {
		return err
	}
	if adapter.Shim == nil {
		return nil
	}
	diagnosis, err := adapter.Shim.DiagnoseShim(orchDir, current, logger)
	if err != nil {
		return err
	}
	if diagnosis.Status == types.CheckStatusOk || diagnosis.Status == types.CheckStatusSkip || diagnosis.Fix == nil {
		return nil
	}
	// An undeclared `destructive` means a safe fix; only a declared one is left for the operator.
	if diagnosis.Fix.Destructive != nil && *diagnosis.Fix.Destructive {
		return nil
	}
	if diagnosis.Fix.Apply != nil {
		if err := diagnosis.Fix.Apply(); err != nil {
			return err
		}
	}
	*refreshed = append(*refreshed, id)
	return nil
}
