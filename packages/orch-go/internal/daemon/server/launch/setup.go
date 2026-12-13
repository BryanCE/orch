package launch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Say prints one line of setup output for the CLI.
type Say func(line string)

// collector holds the lines a step prints, for its answer.
type collector struct {
	lines []string
}

// newCollector is an empty collector.
func newCollector() *collector {
	return &collector{lines: []string{}}
}

// say appends one line of output.
func (c *collector) say(line string) {
	c.lines = append(c.lines, line)
}

// discard drops a line of output.
func discard(string) {}

// currentHostOs is the operating system this process runs on, as the name the path and install helpers read.
func currentHostOs() string {
	return string(host.HostOsCurrent())
}

// fileExists reports whether a path exists.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// isNixOs reports whether this host is NixOS.
func isNixOs() bool {
	return host.IsNixOs(host.HostOsCurrent(), fileExists)
}

// stringPtr is a pointer to a string.
func stringPtr(value string) *string {
	return &value
}

// containsString reports whether a list holds a value.
func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// logFields builds log fields from alternating names and string values.
func logFields(pairs ...string) map[string]types.LogValue {
	fields := make(map[string]types.LogValue, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		data, _ := json.Marshal(pairs[i+1]) // a string always marshals
		fields[pairs[i]] = types.LogValue(data)
	}
	return fields
}

// installShell is the shell an install command is written for: PowerShell on Windows, sh elsewhere.
func installShell(cmd string) (string, []string) {
	if currentHostOs() == string(types.HostOsWindows) {
		return "powershell.exe", []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", cmd}
	}
	return "sh", []string{"-c", cmd}
}

// runInstall installs one prerequisite. A failure names the command to run by hand.
func runInstall(ctx context.Context, logger types.Logger, bin, cmd string, say Say, runner run.Runner) {
	shell, args := installShell(cmd)
	say(fmt.Sprintf("  Installing %s...", bin))
	if _, err := runner(ctx, run.Command{Name: shell, Args: args}); err != nil {
		logger.Warn("setup.install-failed", logFields("bin", bin, "command", cmd), nil)
		say(fmt.Sprintf("  %s install failed - run manually: %s", bin, cmd))
	}
}

// copyTree copies a file, or a directory tree, from src to dest, as Node's recursive cpSync does. A symlink is copied as a link.
func copyTree(src, dest string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dest)
	case info.IsDir():
		if err := os.MkdirAll(dest, 0o777); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyTree(filepath.Join(src, entry.Name()), filepath.Join(dest, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	default:
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, data, info.Mode().Perm())
	}
}

// copyBin copies src to dest, and reports the copy as the way the bin was wired.
func copyBin(src, dest string) (string, error) {
	if err := copyTree(src, dest); err != nil {
		return "", err
	}
	return "copy", nil
}

// symlinkOrCopyBin links dest to src. Windows refuses a symlink to an account without Developer Mode, so a copy is the
// only link it will make, and setup finishes there rather than aborting on EPERM.
func symlinkOrCopyBin(src, dest string) (string, error) {
	if err := os.Symlink(src, dest); err == nil {
		return "link", nil
	}
	return copyBin(src, dest)
}

// linkBin points dest at src, replacing any existing entry (symlink, or a full copy under --copy).
func linkBin(src, dest string, copyBins bool, say Say) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o777); err != nil {
		return err
	}
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	var wired string
	var err error
	if copyBins {
		wired, err = copyBin(src, dest)
	} else {
		wired, err = symlinkOrCopyBin(src, dest)
	}
	if err != nil {
		return err
	}
	if wired == "copy" {
		say(fmt.Sprintf("  %s (copy)", dest))
	} else {
		say(fmt.Sprintf("  %s %s %s", dest, util.ARROW, src))
	}
	return nil
}

// missingPrerequisite is a prerequisite that is not on PATH, with the command that installs it.
type missingPrerequisite struct {
	bin string
	cmd string
}

// manualPrerequisite is a prerequisite setup cannot install, with where to learn how.
type manualPrerequisite struct {
	id  string
	url string
}

// prerequisiteProbe is what the probe found missing, and what must be installed by hand.
type prerequisiteProbe struct {
	missing []missingPrerequisite
	manual  []manualPrerequisite
}

// presenceLine formats a provider's presence and includes its binary path when known.
func presenceLine(found bool, id, binPath string) string {
	status := "MISSING "
	if found {
		status = "ok      "
	}
	suffix := ""
	if binPath != "" {
		suffix = "  (" + binPath + ")"
	}
	return "  " + status + id + suffix
}

// pathLookup finds a binary on the PATH that getenv reads, as the binary status probe needs it.
func pathLookup(getenv func(string) string) func(string) *string {
	return func(bin string) *string {
		found := util.BinaryPath(getenv, bin, currentHostOs())
		if found == "" {
			return nil
		}
		return &found
	}
}

// installCommand is the install command for this host, or nil when there is none.
func installCommand(entry *types.Prerequisite) *string {
	return shared.InstallCommand(entry, isNixOs(), shared.HostOs(currentHostOs()))
}

// installQueue collects install commands and manual instructions for missing prerequisites.
type installQueue struct {
	getenv  func(string) string
	missing []missingPrerequisite
	manual  []manualPrerequisite
}

// hasMissing reports whether a bin is already queued.
func (q *installQueue) hasMissing(bin string) bool {
	for _, candidate := range q.missing {
		if candidate.bin == bin {
			return true
		}
	}
	return false
}

// queueNeeds queues missing dependencies before the provider that needs them.
func (q *installQueue) queueNeeds(entry *types.Prerequisite) {
	if entry == nil {
		return
	}
	for _, need := range entry.Needs {
		if util.BinaryOnPath(q.getenv, need, currentHostOs()) {
			continue
		}
		var needEntry *types.Prerequisite
		if known, ok := shared.Prerequisites[need]; ok {
			needEntry = &known
		}
		needCmd := installCommand(needEntry)
		if needCmd != nil && !q.hasMissing(need) {
			q.missing = append(q.missing, missingPrerequisite{bin: need, cmd: *needCmd})
		}
	}
}

// queue queues one missing prerequisite, or records how to install it manually.
func (q *installQueue) queue(id string, entry *types.Prerequisite) {
	if cmd := installCommand(entry); cmd != nil {
		q.queueNeeds(entry)
		if !q.hasMissing(id) {
			q.missing = append(q.missing, missingPrerequisite{bin: id, cmd: *cmd})
		}
		return
	}
	if entry != nil && entry.DocsUrl != nil {
		q.manual = append(q.manual, manualPrerequisite{id: id, url: *entry.DocsUrl})
		return
	}
	q.manual = append(q.manual, manualPrerequisite{id: id, url: "(no installer known - install manually)"})
}

// probeAdapters reports each selected adapter and its bindings, queuing the missing binaries.
func probeAdapters(selected []types.AgentAdapter, bins types.BinaryStatus, getenv func(string) string, say Say, queue func(string, *types.Prerequisite)) error {
	for i := range selected {
		adapter := &selected[i]
		id := string(adapter.Id)
		binPath := ""
		if bins[id] {
			binPath = util.BinaryPath(getenv, id, currentHostOs())
		}
		say(presenceLine(binPath != "", id, binPath))
		if !bins[id] {
			queue(id, &adapter.Install)
		}
	}
	checks, err := doctor.CheckBindingPrerequisites(doctor.DoctorAdaptersOf(selected), pathLookup(getenv))
	if err != nil {
		return err
	}
	for _, binding := range checks {
		status := "MISSING "
		if binding.Status == types.CheckStatusOk {
			status = "ok      "
		}
		say("  " + status + binding.Detail)
	}
	bindings, err := shared.BindingPrerequisites(selected)
	if err != nil {
		return err
	}
	for _, binding := range bindings {
		if !util.BinaryOnPath(getenv, binding.Command, currentHostOs()) {
			install := binding.Acp.Install()
			queue(binding.Command, &install)
		}
	}
	return nil
}

// probeBackends reports each selected backend and queues those that are unavailable.
func probeBackends(ctx context.Context, backendIDs []orchd.BackendId, bins types.BinaryStatus, getenv func(string) string, say Say, queue func(string, *types.Prerequisite)) error {
	for _, id := range backendIDs {
		backend, ok := registry.GetBackend(string(id))
		if !ok {
			return fmt.Errorf("unknown backend %s", id)
		}
		available, err := backend.IsAvailable(ctx)
		if err != nil {
			return err
		}
		name := string(id)
		binPath := ""
		if available && bins[name] {
			binPath = util.BinaryPath(getenv, name, currentHostOs())
		}
		say(presenceLine(available, name, binPath))
		if !available {
			install := backend.Install()
			queue(name, &install)
		}
	}
	return nil
}

// probePrerequisites probes each selected provider's prerequisite binaries, reporting each, and queues what is missing.
// Prerequisites are scoped to the selected providers only. Each selected provider id is probed under the id-is-binary
// invariant; install-only dependencies are resolved from the provider's declared needs and are never probed as an
// unconditional requirement.
func probePrerequisites(ctx context.Context, getenv func(string) string, packageRoot string, db *store.Store, adapterIDs []types.AdapterId, backendIDs []orchd.BackendId, say Say) (prerequisiteProbe, error) {
	ids := make([]string, 0, len(adapterIDs)+len(backendIDs))
	for _, id := range adapterIDs {
		ids = append(ids, string(id))
	}
	for _, id := range backendIDs {
		ids = append(ids, string(id))
	}
	bins := doctor.BinaryStatus(ids, pathLookup(getenv))
	selected := make([]types.AgentAdapter, 0, len(adapterIDs))
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(string(id), packageRoot, db)
		if err != nil {
			return prerequisiteProbe{}, err
		}
		selected = append(selected, adapter)
	}
	installs := &installQueue{getenv: getenv}
	if err := probeAdapters(selected, bins, getenv, say, installs.queue); err != nil {
		return prerequisiteProbe{}, err
	}
	if err := probeBackends(ctx, backendIDs, bins, getenv, say, installs.queue); err != nil {
		return prerequisiteProbe{}, err
	}
	return prerequisiteProbe{missing: installs.missing, manual: installs.manual}, nil
}

// SetupPrerequisites answers setup-prerequisites: what is here, and what is missing with the command that installs it.
func SetupPrerequisites(ctx context.Context, getenv func(string) string, packageRoot string, db *store.Store, params wire.SetupPrerequisitesParams) (wire.SetupPrerequisitesResult, error) {
	c := newCollector()
	probe, err := probePrerequisites(ctx, getenv, packageRoot, db, params.Adapters, params.Backends, c.say)
	if err != nil {
		return wire.SetupPrerequisitesResult{}, err
	}
	for _, manual := range probe.manual {
		c.say(fmt.Sprintf("  install %s manually: %s", manual.id, manual.url))
	}
	skillDirs := []string{}
	seen := map[string]bool{}
	for _, id := range params.Adapters {
		adapter, err := adapters.ResolveAdapter(string(id), packageRoot, db)
		if err != nil {
			return wire.SetupPrerequisitesResult{}, err
		}
		if adapter.SkillsDir != nil && !seen[*adapter.SkillsDir] {
			seen[*adapter.SkillsDir] = true
			skillDirs = append(skillDirs, *adapter.SkillsDir)
		}
	}
	result := wire.SetupPrerequisitesResult{
		Lines: c.lines,
		Missing: make([]struct {
			Bin string `json:"bin"`
			Cmd string `json:"cmd"`
		}, 0, len(probe.missing)),
		SkillDirs: skillDirs,
	}
	for _, missing := range probe.missing {
		result.Missing = append(result.Missing, struct {
			Bin string `json:"bin"`
			Cmd string `json:"cmd"`
		}{Bin: missing.bin, Cmd: missing.cmd})
	}
	return result, nil
}

// SetupInstall answers setup-install: it installs the named missing prerequisites in the probe's order, so a provider's
// needs (a runtime before the harness that needs it) land first.
func SetupInstall(ctx context.Context, getenv func(string) string, packageRoot string, db *store.Store, logger types.Logger, params wire.SetupInstallParams, runner run.Runner) (wire.SetupInstallResult, error) {
	c := newCollector()
	// The probe's own report was the setup-prerequisites answer; only what is missing counts here.
	probe, err := probePrerequisites(ctx, getenv, packageRoot, db, params.Adapters, params.Backends, discard)
	if err != nil {
		return wire.SetupInstallResult{}, err
	}
	for _, candidate := range probe.missing {
		if !containsString(params.Bins, candidate.bin) {
			continue
		}
		runInstall(ctx, logger, candidate.bin, candidate.cmd, c.say, runner)
		// fresh installs land in ~/.bun/bin or ~/.local/bin before the shell rc picks them up
		home := shared.HomeDir(getenv)
		path := strings.Join([]string{filepath.Join(home, ".bun", "bin"), filepath.Join(home, ".local", "bin"), getenv("PATH")}, string(os.PathListSeparator))
		if err := os.Setenv("PATH", path); err != nil {
			return wire.SetupInstallResult{}, err
		}
		updated := func(key string) string {
			if key == "PATH" {
				return path
			}
			return getenv(key)
		}
		now := util.BinaryPath(updated, candidate.bin, currentHostOs())
		if now != "" {
			c.say(fmt.Sprintf("  ok      %s  (%s)", candidate.bin, now))
		} else {
			c.say(fmt.Sprintf("  %s still not on PATH - open a new shell and re-run orch setup", candidate.bin))
		}
	}
	return wire.SetupInstallResult{Lines: c.lines}, nil
}

// PlanShimInstall is how setup installs an adapter's integration: invoke the adapter's shim role, or answer that the
// environment has none. Exactly one of the two results is set.
func PlanShimInstall(adapter types.AgentAdapter) (types.ShimRole, *types.ShimBoundaryAnswer) {
	if adapter.Shim != nil {
		return adapter.Shim, nil
	}
	return nil, &types.ShimBoundaryAnswer{
		Outcome:  "answer",
		Reason:   "no-environment-role",
		ExitCode: 0,
		Text:     fmt.Sprintf("%s: no environment integration role - agents will lack presence reporting", adapter.Id),
	}
}

// installAdapterShims installs every selected adapter's integration through its own provider port. It returns the gaps:
// an adapter expected to install a shim but unable to. Every selected adapter is tried on every run, since installShim is
// idempotent and additive; an adapter with no shim role is a recorded gap, never silently skipped.
func installAdapterShims(orchDir types.OrchDir, settings types.OrchSettings, logger types.Logger, packageRoot string, db *store.Store, adapterIDs []types.AdapterId, copyBins bool, say Say) ([]string, error) {
	gaps := []string{}
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(string(id), packageRoot, db)
		if err != nil {
			return nil, err
		}
		role, answer := PlanShimInstall(adapter)
		if role == nil {
			logger.Warn("setup.shim-unavailable", logFields("adapter", string(id), "reason", answer.Reason), nil)
			say("  ANSWER " + answer.Text)
			gaps = append(gaps, answer.Text)
			continue
		}
		if err := role.InstallShim(orchDir, settings, logger, &types.ShimInstallOpts{Copy: &copyBins}); err != nil {
			message := util.ErrorMessage(err)
			gap := fmt.Sprintf("%s: integration install failed - %s", id, message)
			logger.Warn("setup.shim-install-failed", logFields("adapter", string(id), "error", message), nil)
			say("  WARNING " + gap)
			gaps = append(gaps, gap)
		}
	}
	return gaps, nil
}

// alignEntrypointToRuntime points the installed entrypoint at the runtime just recorded. Without this a deno or bun
// install ends setup with a failing runtime check and a fix to run by hand, because the build that produced the
// entrypoint predates the choice.
func alignEntrypointToRuntime(getenv func(string) string, runtimeValue orchd.OrchRuntime, say Say) {
	entrypoint := util.BinaryPath(getenv, "orch", currentHostOs())
	if entrypoint == "" {
		return
	}
	target, err := filepath.EvalSymlinks(entrypoint)
	if err != nil {
		// A dangling link is doctor's to report; leave it alone rather than write through it.
		return
	}
	if current := doctor.ShebangRuntime(target); current != nil && *current == runtimeValue {
		return
	}
	if err := doctor.WriteShebangRuntime(target, runtimeValue); err != nil {
		say(fmt.Sprintf("  could not point %s at %s: %s. Re-run setup as the owner of that file, or choose runtime node.", target, runtimeValue, util.ErrorMessage(err)))
		return
	}
	say(fmt.Sprintf("  entrypoint %s now runs under %s", target, runtimeValue))
}

// realTarget is the file a path resolves to through its symlinks, and whether it resolves at all.
func realTarget(file string) (string, bool) {
	target, err := filepath.EvalSymlinks(file)
	if err != nil {
		return "", false
	}
	return target, true
}

// binOnPath is a bin orch wires, with the path it resolves to on PATH and the file in this package it should point at.
type binOnPath struct {
	name       string
	resolved   string
	packageBin string
}

// repointBin repoints a bin already on PATH. It leaves the bin when it is this package's, or another tool's.
func repointBin(bin binOnPath, pkgRoot string, copyBins bool, say Say) {
	target, linked := realTarget(bin.resolved)
	owner := ""
	if linked {
		owner = util.OrchRootAbove(target)
	}
	if linked && owner == pkgRoot {
		say(fmt.Sprintf("  ok      %s  (%s)", bin.name, bin.resolved))
		return
	}
	if linked && owner == "" {
		say(fmt.Sprintf("  skipped %s: %s is not orch's; put %s ahead of it on PATH", bin.name, bin.resolved, filepath.Dir(bin.packageBin)))
		return
	}
	if err := linkBin(bin.packageBin, bin.resolved, copyBins, say); err != nil {
		say(fmt.Sprintf("  could not replace stale %s at %s: %s", bin.name, bin.resolved, util.ErrorMessage(err)))
		return
	}
	say(fmt.Sprintf("  replaced stale bin %s  (%s)", bin.name, bin.resolved))
}

// WireBinaries wires the orch and orch-ding bins onto PATH (the repo-clone case; `bun add -g` already links bins).
func WireBinaries(getenv func(string) string, pkgRoot string, copyBins bool, say Say) error {
	say("bins:")
	binDir := filepath.Join(shared.HomeDir(getenv), ".local", "bin")
	bins := []struct {
		name string
		rel  string
	}{
		{name: "orch", rel: filepath.Join("dist", "bin", "orch.js")},
		{name: notify.ORCH_DING_BIN, rel: filepath.Join("dist", "bin", notify.ORCH_DING_BIN+".js")},
	}
	for _, bin := range bins {
		resolved := util.BinaryPath(getenv, bin.name, currentHostOs())
		packageBin := filepath.Join(pkgRoot, bin.rel)
		if resolved != "" {
			repointBin(binOnPath{name: bin.name, resolved: resolved, packageBin: packageBin}, pkgRoot, copyBins, say)
			continue
		}
		if err := linkBin(packageBin, filepath.Join(binDir, bin.name), copyBins, say); err != nil {
			return err
		}
	}
	return nil
}

// diagnoseAdapters validates each selected, installed adapter through its own provider port.
func diagnoseAdapters(orchDir types.OrchDir, settings types.OrchSettings, logger types.Logger, packageRoot string, db *store.Store, adapterIDs []types.AdapterId, say Say) error {
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(string(id), packageRoot, db)
		if err != nil {
			return err
		}
		if adapter.Shim == nil {
			continue
		}
		result, err := adapter.Shim.DiagnoseShim(orchDir, settings, logger)
		if err != nil {
			return err
		}
		say(fmt.Sprintf("  %s %s: %s", strings.ToUpper(string(result.Status)), result.Label, result.Detail))
	}
	return nil
}

// smokeBlocker is why a headless smoke round-trip cannot run here, or nil when it can. The smoke launches the default
// adapter's binary, so a missing harness is as disqualifying as a missing backend.
func smokeBlocker(ctx context.Context, getenv func(string) string, settings types.OrchSettings) *string {
	headless := string(types.BackendIdHeadless)
	backend, err := registry.ResolveBackend(ctx, registry.ResolveBackendOptions{Configured: &headless})
	if err != nil {
		return stringPtr("headless backend is unavailable here")
	}
	available, err := backend.IsAvailable(ctx)
	if err != nil || !available {
		return stringPtr("headless backend is unavailable here")
	}
	adapter := settings.Defaults.Adapter
	if adapter == nil {
		return stringPtr("no default harness is recorded")
	}
	if !util.BinaryOnPath(getenv, string(*adapter), currentHostOs()) {
		return stringPtr(fmt.Sprintf("%s is not on PATH", *adapter))
	}
	return nil
}

// SetupIntegrate answers setup-integrate: each harness's integration, orch's bins, the entrypoint's runtime, then each
// integration's own diagnosis. It reads settings.json as setup just recorded it. pkgRoot is the installed orch package.
func SetupIntegrate(ctx context.Context, getenv func(string) string, services types.DaemonServices, db *store.Store, params wire.SetupIntegrateParams, pkgRoot string) (wire.SetupIntegrateResult, error) {
	c := newCollector()
	record, err := services.Settings.Reload()
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	if record == nil {
		return wire.SetupIntegrateResult{}, fmt.Errorf("setup recorded no settings in %s", services.Settings.File())
	}
	project, err := services.SettingsFor(nil)
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	settings := project.Settings
	gaps, err := installAdapterShims(services.OrchDir, settings, services.Logger, pkgRoot, db, params.Adapters, params.Copy, c.say)
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	if err := WireBinaries(getenv, pkgRoot, params.Copy, c.say); err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	alignEntrypointToRuntime(getenv, params.Runtime, c.say)
	if err := diagnoseAdapters(services.OrchDir, settings, services.Logger, pkgRoot, db, params.Adapters, c.say); err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	return wire.SetupIntegrateResult{Lines: c.lines, Gaps: gaps, SmokeBlocker: smokeBlocker(ctx, getenv, settings)}, nil
}
