package doctor

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	orchsettings "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func runnerFailure(id string, label string, detail string) types.CheckResult {
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: detail}}
}

// isolated runs one check and turns an error it returns into the check's own failure.
func isolated(id string, label string, check func() (types.CheckResult, error)) types.CheckResult {
	found, err := check()
	if err != nil {
		return runnerFailure(id, label, err.Error())
	}
	return found
}

// runnerPlain is a check that cannot fail.
func runnerPlain(check func() types.CheckResult) func() (types.CheckResult, error) {
	return func() (types.CheckResult, error) { return check(), nil }
}

// settingsDependent runs a check that needs settings.json readable: a file with unreadable keys skips it.
func settingsDependent(reg *orchsettings.Registry, orchDir types.OrchDir, current *types.OrchSettings, id string, label string, check func(current *types.OrchSettings) (types.CheckResult, error)) types.CheckResult {
	defects, err := orchsettings.SettingsDefects(reg, string(orchsettings.SettingsPath(string(orchDir))))
	if err != nil {
		return runnerFailure(id, label, err.Error())
	}
	if len(defects) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusSkip, Detail: "settings.json has " + strconv.Itoa(len(defects)) + " unreadable key(s); fix: orch settings"}}
	}
	return isolated(id, label, func() (types.CheckResult, error) { return check(current) })
}

// driverProbe asks an adapter's server who it is.
type driverProbe struct {
	driver types.HeldSessionDriver
}

func (p driverProbe) Probe(ctx context.Context, open types.SessionOpenContext) (bindingIdentity, error) {
	identity, err := p.driver.Probe(ctx, open)
	if err != nil {
		return bindingIdentity{}, err
	}
	name, version := identity.Name, identity.Version
	return bindingIdentity{Name: orchd.Some(name), Version: orchd.Some(version)}, nil
}

// DoctorAdaptersOf is the adapter facts the binary checks consume.
func DoctorAdaptersOf(resolved []types.AgentAdapter) []doctorAdapter {
	doctors := make([]doctorAdapter, 0, len(resolved))
	for _, adapter := range resolved {
		doctor := doctorAdapter{ID: adapter.Id}
		if adapter.Acp != nil {
			doctor.Binding = &bindingDefinition{Argv: adapter.Acp.Argv(types.SpawnOpts{}), Value: adapter.Acp}
		}
		if adapter.Server != nil {
			doctor.Server = driverProbe{driver: adapter.Server}
		}
		doctors = append(doctors, doctor)
	}
	return doctors
}

// checkLiveFleetPairs validates every distinct live adapter/backend composition independently.
func checkLiveFleetPairs(ctx context.Context, backends *registry.Registry, orchDir types.OrchDir, db *store.Store, book *presence.Book, packageRoot string, current types.OrchSettings, logger types.Logger) ([]types.CheckResult, error) {
	held, err := book.LoadPresence(ctx)
	if err != nil {
		return nil, err
	}
	// The map holds no order of its own, so the presence is read in key order.
	keys := slices.Sorted(maps.Keys(held))
	type pairKey struct {
		adapter types.AdapterId
		backend types.BackendId
	}
	seen := map[pairKey]struct{}{}
	pairs := make([]pairKey, 0)
	for _, key := range keys {
		entry := held[key]
		if entry.Liveness != "alive" {
			continue
		}
		view, err := db.AgentView(ctx, types.AgentId(entry.Key))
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
		backend := types.BackendId("")
		if view.Environment.Plexer.Set {
			backend = types.BackendId(view.Environment.Plexer.Value)
		}
		pair := pairKey{adapter: types.AdapterId(adapter), backend: backend}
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
			results[index] = checkLivePair(ctx, backends, orchDir, book, packageRoot, current, logger, pair.adapter, pair.backend)
		}(index, pair)
	}
	wait.Wait()
	return results, nil
}

func checkLivePair(ctx context.Context, backends *registry.Registry, orchDir types.OrchDir, book *presence.Book, packageRoot string, current types.OrchSettings, logger types.Logger, adapterID types.AdapterId, backendID types.BackendId) types.CheckResult {
	id := "fleet-pair-" + string(adapterID) + "-" + string(backendID)
	label := string(adapterID) + " + " + string(backendID) + " live pair"
	adapter, err := adapters.ResolveAdapter(adapterID, packageRoot, book)
	if err != nil {
		return runnerFailure(id, label, err.Error())
	}
	if _, found := backends.GetBackend(types.BackendId(backendID)); !found {
		return runnerFailure(id, label, "unknown backend "+js.Quote(string(backendID)))
	}
	diagnosis := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "shim-" + string(adapterID), Label: string(adapterID) + " integration", Status: types.CheckStatusSkip, Detail: string(adapterID) + " declares no integration shim"}}
	if adapter.Shim != nil {
		diagnosis, err = adapter.Shim.DiagnoseShim(ctx, orchDir, current, logger)
		if err != nil {
			return runnerFailure(id, label, err.Error())
		}
	}
	diagnosis.Id, diagnosis.Label = id, label
	diagnosis.Detail = string(adapterID) + "/" + string(backendID) + ": " + diagnosis.Detail
	return diagnosis
}

// DoctorContext is what orchd runs doctor with: its own services, and the transport its server answers on.
type DoctorContext struct {
	// settingsRegistry declares the settings doctor checks.
	settingsRegistry *orchsettings.Registry
	OrchDir          types.OrchDir
	Logger           types.Logger
	Models           types.ModelCatalogue
	// SettingsFor is the settings orchd holds: the project file of directory over the global file.
	// Nil: the global file alone.
	SettingsFor func(directory orchd.Optional[string]) (types.ProjectSettings, error)
	// Project is the project directory doctor checks the project file of: the asking CLI's.
	Project string
	Socket  orchd.Optional[string]
	// Pipes starts each installed ACP binding to ask who it is, and Binding asks it.
	Pipes   types.PipesProvider
	Binding bindingProbe
	// Client asks the registry which orch release is out.
	Client *http.Client
	// Store is the store doctor reads.
	Store *store.Store
	// Presence is the presence orchd holds of the agents in Store.
	Presence *presence.Book
	// Backends is the backends orchd composed.
	Backends *registry.Registry
	// Getenv, HostOS, TempDir and Home are what doctor reads of the machine.
	Getenv  func(string) string
	Environ func() []string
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
	CommandNames func() ([]string, error)
	// Installed is the manifest of the installed orch.
	Installed util.PackageManifest
	// Observations say which runtime orch runs under.
	Observations types.RuntimeObservations
	// Now reads the clock.
	Now func() time.Time
}

// doctorSettings are the settings doctor derives its provider checks from: the ones orchd holds. An absent
// file reads as none, and so does a malformed one orchd never loaded: checkSettingsFile reports it, and
// doctor never refuses to run for want of configuration.
type doctorSettings struct {
	settings *types.OrchSettings
	// projectFile is the asking CLI's project file over the global file's, for the checks project overrides apply to.
	projectFile       *types.ProjectSettings
	enabledAdapters   []types.AdapterId
	enabledBackends   []string
	configuredBackend orchd.Optional[string]
	// loadErr is why orchd's settings could not be read: the settings check reports it.
	loadErr error
}

func readDoctorSettings(services DoctorContext) (doctorSettings, error) {
	install, err := services.SettingsFor(orchd.Optional[string]{})
	if err != nil {
		return doctorSettings{enabledAdapters: []types.AdapterId{}, enabledBackends: []string{}, loadErr: err}, nil
	}
	current := &install.Settings
	project := services.Project
	projectFile, err := services.SettingsFor(orchd.Some(project))
	if err != nil {
		return doctorSettings{}, err
	}
	backends := make([]string, 0, len(current.Enabled.Backends))
	for _, backend := range current.Enabled.Backends {
		backends = append(backends, string(backend))
	}
	var configured orchd.Optional[string]
	if current.Defaults.Backend.Set {
		backend := string(current.Defaults.Backend.Value)
		configured = orchd.Some(backend)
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
func RunDoctor(ctx context.Context, thisHost hosts.Here, liveness *processplace.Liveness, services DoctorContext) ([]types.CheckResult, error) {
	orchDir, logger, db := services.OrchDir, services.Logger, services.Store
	read, err := readDoctorSettings(services)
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
			return isolated("bins", "Required binaries", runnerPlain(func() types.CheckResult { return checkBins(bins, enabledIDs) }))
		},
		func() types.CheckResult {
			return isolated("orch-install", "One orch install", runnerPlain(func() types.CheckResult {
				return checkSingleInstall(orchInstalls(util.BinaryPaths(services.Getenv, "orch", services.HostOS)))
			}))
		},
	}
	for _, id := range enabledIDs {
		head = append(head, adapterHeadChecks(ctx, services, current, bins, id)...)
	}
	var wait sync.WaitGroup
	headResults := startTasks(&wait, head)

	probes, err := startAdapterProbes(ctx, &wait, services, read.enabledAdapters, current)
	if err != nil {
		wait.Wait()
		return nil, err
	}

	var tail []func() types.CheckResult
	add := func(id string, label string, check func() (types.CheckResult, error)) {
		tail = append(tail, func() types.CheckResult { return isolated(id, label, check) })
	}
	addSettingsDependent := func(settings *types.OrchSettings, id string, label string, check func(current *types.OrchSettings) (types.CheckResult, error)) {
		tail = append(tail, func() types.CheckResult {
			return settingsDependent(services.settingsRegistry, orchDir, settings, id, label, check)
		})
	}
	add("backend-environments", "Backend environments", runnerPlain(func() types.CheckResult {
		return describeBackendEnvironments(ctx, services.Backends, read.enabledBackends, read.configuredBackend)
	}))
	add("backend-versions", "Backend versions", runnerPlain(func() types.CheckResult { return checkBackendVersions(ctx, services.Backends) }))
	add("declared-vs-reality", "Declared vs reality", func() (types.CheckResult, error) {
		return checkDeclaredVsReality(ctx, thisHost, liveness, services.Backends, orchDir, db, nil)
	})
	add("malformed-presence", "Malformed presence records", func() (types.CheckResult, error) { return checkMalformedPresenceRecords(orchDir) })
	add("dead-agents", "Dead agent rows", func() (types.CheckResult, error) { return checkDeadAgents(ctx, db, services.Presence, now()) })
	add("store", "Store", runnerPlain(func() types.CheckResult { return checkStore(ctx, string(orchDir)) }))
	add("unscoped-tasks", "Unscoped queue tasks", runnerPlain(func() types.CheckResult { return checkUnscopedTasks(ctx, db, now()) }))
	add("unrunnable-tasks", "Unrunnable queue tasks", func() (types.CheckResult, error) { return checkUnrunnableTasks(ctx, db, now()) })
	add("extension-staleness", "Extension staleness", func() (types.CheckResult, error) {
		return checkExtensionStaleness(ctx, orchDir, services.Presence, services.PackageRoot, services.BundlePath)
	})
	add("help-docs", "Help docs", func() (types.CheckResult, error) {
		names, err := services.CommandNames()
		if err != nil {
			return types.CheckResult{}, err
		}
		return checkHelpDocs(services.PackageRoot, names), nil
	})
	add("settings", "Settings validity", runnerPlain(func() types.CheckResult {
		return withLoadError(checkSettingsFile(ctx, services.settingsRegistry, orchDir), read.loadErr)
	}))
	add("project-settings", "Project settings", runnerPlain(func() types.CheckResult { return checkProjectSettings(ctx, projectFile) }))
	add("runtime", "Declared runtime", runnerPlain(func() types.CheckResult {
		if current == nil {
			return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "runtime", Label: "Declared runtime", Status: types.CheckStatusSkip, Detail: "settings unavailable"}}
		}
		return checkRuntime(*current, services.Observations, services.Getenv)
	}))
	addSettingsDependent(current, "skill-links", "Skill links", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkSkillLinks(settings, assets.Files, services.Getenv), nil
	})
	addSettingsDependent(current, "spawn-limits", "Spawn limits", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkSpawnLimits(ctx, settings), nil
	})
	addSettingsDependent(current, "provenance-depth", "Provenance depth", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkProvenanceDepth(ctx, db, settings)
	})
	addSettingsDependent(current, "unclaimed-agents", "Unclaimed agents", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkUnclaimedAgents(ctx, db, settings, float64(now().UnixMilli()))
	})
	addSettingsDependent(merged, "command-locks", "Command locks", func(settings *types.OrchSettings) (types.CheckResult, error) {
		var unresolved error
		result := checkCommandLocks(ctx, settings, func(id types.AdapterId) bool {
			adapter, err := adapters.ResolveAdapter(id, services.PackageRoot, services.Presence)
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
		return checkGrantSigning(ctx, orchDir, grants, db, now, services.Getenv, services.Environ(), services.PackageRoot, runtime.GOOS, runtime.GOARCH, services.Runner), nil
	})
	addSettingsDependent(current, "orch-release", "orch release", func(settings *types.OrchSettings) (types.CheckResult, error) {
		var update *types.UpdateSettings
		if settings != nil {
			update = &settings.Update
		}
		return checkOrchRelease(ctx, update, services.Installed, services.Client), nil
	})
	add("notifications", "Desktop notifications", runnerPlain(func() types.CheckResult { return checkNotifications(ctx, services.Backends, bins) }))
	addSettingsDependent(current, "notify-sinks", "Notification sinks", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkNotifySinks(ctx, services.Backends, settings, bins), nil
	})
	add("notifiers", "Notifiers", func() (types.CheckResult, error) { return checkNotifiers(ctx, orchDir, current, logger) })
	add("orchdir-location", "ORCH_DIR location", runnerPlain(func() types.CheckResult { return checkOrchDirLocation(ctx, services.Getenv, orchDir) }))
	add("orchd-registration", "orchd registration", runnerPlain(func() types.CheckResult {
		return checkDaemonRegistration(ctx, services.Getenv, services.HostOS, services.TempDir, services.Home, services.Alive)
	}))
	add("orchd", "orchd presence", runnerPlain(func() types.CheckResult { return checkDaemonPresence(ctx, orchDir, services.Alive) }))
	add("orchd-staleness", "orchd code", func() (types.CheckResult, error) { return checkDaemonStaleness(ctx, orchDir) })
	add("orchd-lock", "orchd lock", runnerPlain(func() types.CheckResult { return checkDaemonLock(ctx, orchDir, services.Alive) }))
	add("orchd-socket", "orchd socket", runnerPlain(func() types.CheckResult { return checkDaemonSocket(services.Socket, int64(os.Getpid())) }))
	add("os-executors", "OS-side executors", runnerPlain(func() types.CheckResult {
		return checkOsExecutors(ctx, services.Getenv, services.HostOS, services.TempDir, services.Home, services.Alive)
	}))
	addSettingsDependent(merged, "worktree-gitignore", "Worktree gitignore", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkWorktreeGitignore(ctx, services.Getenv, settings, services.Project, services.Runner)
	})
	addSettingsDependent(current, "worktree-provider", "Worktree provider", func(settings *types.OrchSettings) (types.CheckResult, error) {
		return checkWorktreeProvider(ctx, services.Getenv, settings, services.Runner)
	})
	tailResults := startTasks(&wait, tail)
	wait.Wait()
	if probes.bindingErr != nil {
		return nil, probes.bindingErr
	}

	results := append([]types.CheckResult{}, headResults...)
	results = append(results, probes.bindingChecks...)
	results = append(results, probes.serverChecks...)
	results = append(results, probes.livePairs...)
	return append(results, tailResults...), nil
}

// adapterHeadChecks are the checks of one enabled adapter: its binary, its integration shim and its models.
func adapterHeadChecks(ctx context.Context, services DoctorContext, current *types.OrchSettings, bins map[string]bool, id string) []func() types.CheckResult {
	return []func() types.CheckResult{
		func() types.CheckResult {
			return isolated("bin-"+id, id+" binary", runnerPlain(func() types.CheckResult {
				if bins[id] {
					return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "bin-" + id, Label: id + " binary", Status: types.CheckStatusOk, Detail: id + " is on PATH"}}
				}
				return runnerFailure("bin-"+id, id+" binary", id+" is not on PATH")
			}))
		},
		func() types.CheckResult {
			return isolated("shim-"+id, id+" integration", func() (types.CheckResult, error) {
				return diagnoseAdapterShim(ctx, services, current, id)
			})
		},
		func() types.CheckResult {
			return isolated("models-"+id, id+" models", func() (types.CheckResult, error) {
				return checkModelsOfHarness(current, types.AdapterId(id), services.Models, services.PackageRoot, services.Presence)
			})
		},
	}
}

// diagnoseAdapterShim runs an adapter's integration shim diagnosis, or skips one that declares none.
func diagnoseAdapterShim(ctx context.Context, services DoctorContext, current *types.OrchSettings, id string) (types.CheckResult, error) {
	adapter, err := adapters.ResolveAdapter(types.AdapterId(id), services.PackageRoot, services.Presence)
	if err != nil {
		return types.CheckResult{}, err
	}
	if adapter.Shim != nil && current != nil {
		return adapter.Shim.DiagnoseShim(ctx, services.OrchDir, *current, services.Logger)
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "shim-" + id, Label: id + " integration", Status: types.CheckStatusSkip, Detail: id + " declares no integration shim"}}, nil
}

// adapterProbes are the answers of the probes that ask each enabled adapter's binding and server, and
// the live fleet's pairs. They are read once wait is done.
type adapterProbes struct {
	bindingChecks, serverChecks, livePairs []types.CheckResult
	bindingErr                             error
}

// startAdapterProbes starts the adapter probes on wait. With no settings there is nothing to probe.
func startAdapterProbes(ctx context.Context, wait *sync.WaitGroup, services DoctorContext, enabled []types.AdapterId, current *types.OrchSettings) (*adapterProbes, error) {
	probes := &adapterProbes{}
	if current == nil {
		return probes, nil
	}
	resolved := make([]types.AgentAdapter, 0, len(enabled))
	for _, id := range enabled {
		adapter, err := adapters.ResolveAdapter(id, services.PackageRoot, services.Presence)
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, adapter)
	}
	doctors := DoctorAdaptersOf(resolved)
	logger := services.Logger
	wait.Add(3)
	go func() {
		defer wait.Done()
		probes.bindingChecks, probes.bindingErr = checkBindingAnswers(ctx, doctors, services.Binding, current.Timeouts.ACPProbeMS, services.Lookup)
	}()
	go func() {
		defer wait.Done()
		probes.serverChecks = checkServerAnswers(ctx, doctors, types.SessionOpenContext{Logger: logger, Settings: func() types.GlobalSettings { return orchsettings.GlobalSettingsOf(*current) }, Pipes: services.Pipes})
	}()
	go func() {
		defer wait.Done()
		// Pair discovery is supplemental; a broken presence root must not prevent
		// the independent doctor checks from running and reporting their own result.
		if pairs, err := checkLiveFleetPairs(ctx, services.Backends, services.OrchDir, services.Store, services.Presence, services.PackageRoot, *current, logger); err == nil {
			probes.livePairs = pairs
		}
	}()
	return probes, nil
}

// fixesApplied is what ApplyFixes did: the description of each fix it applied, in order.
type fixesApplied struct {
	Applied []string `json:"applied"`
}

// ApplyFixes applies the fix of every result that offers one.
func ApplyFixes(results []types.CheckResult) (fixesApplied, error) {
	applied := []string{}
	for _, result := range results {
		if result.Fix == nil {
			continue
		}
		if result.Apply != nil {
			if err := result.Apply(); err != nil {
				return fixesApplied{Applied: applied}, err
			}
		}
		applied = append(applied, result.Fix.Description)
	}
	return fixesApplied{Applied: applied}, nil
}

// settledFixes is where ApplyFixesUntilSettled ended: the last results, and every fix it applied.
type settledFixes struct {
	Results []types.CheckResult `json:"results"`
	Applied []string            `json:"applied"`
}

// ApplyFixesUntilSettled applies every safe fix, then each fix the last round uncovered: a repaired
// settings.json turns on the checks that need it. It stops at a round with no check it has not already fixed.
func ApplyFixesUntilSettled(initial []types.CheckResult, rerun func() ([]types.CheckResult, error)) (settledFixes, error) {
	results := initial
	fixed := map[string]struct{}{}
	applied := []string{}
	for {
		fresh := make([]types.CheckResult, 0)
		for _, result := range results {
			_, already := fixed[result.Id]
			if result.Fix != nil && !(result.Fix.Destructive.Set && result.Fix.Destructive.Value) && !already {
				fresh = append(fresh, result)
			}
		}
		if len(fresh) == 0 {
			return settledFixes{Results: results, Applied: applied}, nil
		}
		for _, result := range fresh {
			fixed[result.Id] = struct{}{}
		}
		round, err := ApplyFixes(fresh)
		applied = append(applied, round.Applied...)
		if err != nil {
			return settledFixes{Results: results, Applied: applied}, err
		}
		results, err = rerun()
		if err != nil {
			return settledFixes{Results: results, Applied: applied}, err
		}
	}
}

// RefreshStaleShims redeploys the stale integration shim of the harnesses a command actually touches.
// Cheap when current (a live symlink resolves with two stats), so spawn and reload
// run it first: a freshly updated orch must never launch agents on the last
// version's bridge. `harnesses` is required and never widened to "every enabled
// adapter": reloading one harness's agent has no business rewriting another harness's hooks.
func RefreshStaleShims(ctx context.Context, orchDir types.OrchDir, logger types.Logger, harnesses []string, current *types.OrchSettings, packageRoot string, book *presence.Book) []string {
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
		if err := refreshShim(ctx, orchDir, logger, id, *current, packageRoot, book, &refreshed); err != nil {
			// A broken shim diagnosis warns; it never blocks the command that asked.
			message := err.Error()
			logger.Warn("doctor.shim-refresh-failed", orchlog.Text("adapter", id), orchlog.Text("error", message))
			if _, writeErr := fmt.Fprintf(os.Stdout, "warning: %s integration refresh failed: %s\n", id, message); writeErr != nil {
				logger.Warn("doctor.shim-warning-unwritten", orchlog.Text("adapter", id), orchlog.Text("error", writeErr.Error()))
			}
		}
	}
	return refreshed
}

// refreshShim redeploys one harness's shim when its diagnosis names a safe fix.
func refreshShim(ctx context.Context, orchDir types.OrchDir, logger types.Logger, id string, current types.OrchSettings, packageRoot string, book *presence.Book, refreshed *[]string) error {
	adapter, err := adapters.ResolveAdapter(types.AdapterId(id), packageRoot, book)
	if err != nil {
		return err
	}
	if adapter.Shim == nil {
		return nil
	}
	diagnosis, err := adapter.Shim.DiagnoseShim(ctx, orchDir, current, logger)
	if err != nil {
		return err
	}
	if diagnosis.Status == types.CheckStatusOk || diagnosis.Status == types.CheckStatusSkip || diagnosis.Fix == nil {
		return nil
	}
	// An undeclared `destructive` means a safe fix; only a declared one is left for the operator.
	if diagnosis.Fix.Destructive.Set && diagnosis.Fix.Destructive.Value {
		return nil
	}
	if diagnosis.Apply != nil {
		if err := diagnosis.Apply(); err != nil {
			return err
		}
	}
	*refreshed = append(*refreshed, id)
	return nil
}

// withLoadError fails the settings check with the reason orchd could not read its settings, when the file check found nothing wrong.
func withLoadError(result types.CheckResult, loadErr error) types.CheckResult {
	if loadErr == nil || result.Status == types.CheckStatusFail {
		return result
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: result.Id, Label: result.Label, Status: types.CheckStatusFail, Detail: "orchd could not read its settings: " + loadErr.Error()}}
}
