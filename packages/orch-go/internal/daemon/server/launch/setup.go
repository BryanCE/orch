package launch

import (
	"context"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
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

// HostFacts are the host identity setup prerequisite operations use.
type HostFacts struct {
	Os    orchd.HostOs
	NixOs bool
}

// NewHostFacts reads the host identity and NixOS marker once for daemon setup.
func NewHostFacts() HostFacts {
	hostOs := host.HostOsCurrent()
	return HostFacts{
		Os:    hostOs,
		NixOs: host.IsNixOs(hostOs, func(path string) bool { _, err := os.Stat(path); return err == nil }),
	}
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

// installShell is the shell an install command is written for: PowerShell on Windows, sh elsewhere.
func installShell(facts HostFacts, cmd string) (string, []string) {
	if facts.Os == types.HostOsWindows {
		return "powershell.exe", []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", cmd}
	}
	return "sh", []string{"-c", cmd}
}

// runInstall installs one prerequisite. A failure names the command to run by hand.
func runInstall(facts HostFacts, ctx context.Context, logger types.Logger, bin, cmd string, say Say, runner run.Runner) {
	shell, args := installShell(facts, cmd)
	say(fmt.Sprintf("  Installing %s...", bin))
	if _, err := runner(ctx, run.Command{Name: shell, Args: args}); err != nil {
		logger.Warn("setup.install-failed", orchlog.Text("bin", bin), orchlog.Text("command", cmd))
		say(fmt.Sprintf("  %s install failed - run manually: %s", bin, cmd))
	}
}

// copyBin copies src to dest, and reports the copy as the way the bin was wired.
func copyBin(src, dest string) (string, error) {
	if err := util.CopyTree(src, dest); err != nil {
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
func pathLookup(facts HostFacts, getenv func(string) string) func(string) *string {
	return func(bin string) *string {
		found, exists := util.BinaryPath(getenv, bin, string(facts.Os))
		if !exists {
			return nil
		}
		return &found
	}
}

// installCommand is the install command for this host, or nil when there is none.
func installCommand(facts HostFacts, entry *types.Prerequisite) *string {
	return shared.InstallCommand(entry, facts.NixOs, facts.Os)
}

// installQueue collects install commands and manual instructions for missing prerequisites.
type installQueue struct {
	facts   HostFacts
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
		if util.BinaryOnPath(q.getenv, need, string(q.facts.Os)) {
			continue
		}
		var needEntry *types.Prerequisite
		if known, ok := shared.Prerequisite(need); ok {
			needEntry = &known
		}
		needCmd := installCommand(q.facts, needEntry)
		if needCmd != nil && !q.hasMissing(need) {
			q.missing = append(q.missing, missingPrerequisite{bin: need, cmd: *needCmd})
		}
	}
}

// queue queues one missing prerequisite, or records how to install it manually.
func (q *installQueue) queue(id string, entry *types.Prerequisite) {
	if cmd := installCommand(q.facts, entry); cmd != nil {
		q.queueNeeds(entry)
		if !q.hasMissing(id) {
			q.missing = append(q.missing, missingPrerequisite{bin: id, cmd: *cmd})
		}
		return
	}
	if entry != nil && entry.DocsUrl.Set {
		q.manual = append(q.manual, manualPrerequisite{id: id, url: entry.DocsUrl.Value})
		return
	}
	q.manual = append(q.manual, manualPrerequisite{id: id, url: "(no installer known - install manually)"})
}

// probeAdapters reports each selected adapter and its bindings, queuing the missing binaries.
func probeAdapters(facts HostFacts, selected []types.AgentAdapter, bins types.BinaryStatus, getenv func(string) string, say Say, queue func(string, *types.Prerequisite)) error {
	for i := range selected {
		adapter := &selected[i]
		id := string(adapter.Id)
		binPath := ""
		found := false
		if bins[id] {
			binPath, found = util.BinaryPath(getenv, id, string(facts.Os))
		}
		say(presenceLine(found, id, binPath))
		if !bins[id] {
			queue(id, &adapter.Install)
		}
	}
	checks, err := doctor.CheckBindingPrerequisites(doctor.DoctorAdaptersOf(selected), pathLookup(facts, getenv))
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
		if !util.BinaryOnPath(getenv, binding.Command, string(facts.Os)) {
			install := binding.Acp.Install()
			queue(binding.Command, &install)
		}
	}
	return nil
}

// probeBackends reports each selected backend and queues those that are unavailable.
func probeBackends(facts HostFacts, ctx context.Context, backends *registry.Registry, backendIDs []orchd.BackendId, bins types.BinaryStatus, getenv func(string) string, say Say, queue func(string, *types.Prerequisite)) error {
	for _, id := range backendIDs {
		backend, ok := backends.GetBackend(id)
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
			if found, exists := util.BinaryPath(getenv, name, string(facts.Os)); exists {
				binPath = found
			}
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
func probePrerequisites(facts HostFacts, ctx context.Context, backends *registry.Registry, getenv func(string) string, packageRoot string, book *presence.Book, adapterIDs []types.AdapterId, backendIDs []orchd.BackendId, say Say) (prerequisiteProbe, error) {
	ids := make([]string, 0, len(adapterIDs)+len(backendIDs))
	for _, id := range adapterIDs {
		ids = append(ids, string(id))
	}
	for _, id := range backendIDs {
		ids = append(ids, string(id))
	}
	bins := doctor.BinaryStatus(ids, pathLookup(facts, getenv))
	selected := make([]types.AgentAdapter, 0, len(adapterIDs))
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(id, packageRoot, book)
		if err != nil {
			return prerequisiteProbe{}, err
		}
		selected = append(selected, adapter)
	}
	installs := &installQueue{facts: facts, getenv: getenv}
	if err := probeAdapters(facts, selected, bins, getenv, say, installs.queue); err != nil {
		return prerequisiteProbe{}, err
	}
	if err := probeBackends(facts, ctx, backends, backendIDs, bins, getenv, say, installs.queue); err != nil {
		return prerequisiteProbe{}, err
	}
	return prerequisiteProbe{missing: installs.missing, manual: installs.manual}, nil
}

// SetupPrerequisites answers setup-prerequisites: what is here, and what is missing with the command that installs it.
func SetupPrerequisites(facts HostFacts, ctx context.Context, backends *registry.Registry, getenv func(string) string, packageRoot string, book *presence.Book, params wire.SetupPrerequisitesParams) (wire.SetupPrerequisitesResult, error) {
	c := newCollector()
	probe, err := probePrerequisites(facts, ctx, backends, getenv, packageRoot, book, params.Adapters, params.Backends, c.say)
	if err != nil {
		return wire.SetupPrerequisitesResult{}, err
	}
	for _, manual := range probe.manual {
		c.say(fmt.Sprintf("  install %s manually: %s", manual.id, manual.url))
	}
	skillDirs := []string{}
	seen := map[string]bool{}
	for _, id := range params.Adapters {
		adapter, err := adapters.ResolveAdapter(id, packageRoot, book)
		if err != nil {
			return wire.SetupPrerequisitesResult{}, err
		}
		if adapter.SkillsDir.Set && !seen[adapter.SkillsDir.Value] {
			seen[adapter.SkillsDir.Value] = true
			skillDirs = append(skillDirs, adapter.SkillsDir.Value)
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
func SetupInstall(facts HostFacts, ctx context.Context, backends *registry.Registry, getenv func(string) string, packageRoot string, book *presence.Book, logger types.Logger, params wire.SetupInstallParams, runner run.Runner) (wire.SetupInstallResult, error) {
	c := newCollector()
	// The probe's own report was the setup-prerequisites answer; only what is missing counts here.
	probe, err := probePrerequisites(facts, ctx, backends, getenv, packageRoot, book, params.Adapters, params.Backends, discard)
	if err != nil {
		return wire.SetupInstallResult{}, err
	}
	for _, candidate := range probe.missing {
		if !containsString(params.Bins, candidate.bin) {
			continue
		}
		runInstall(facts, ctx, logger, candidate.bin, candidate.cmd, c.say, runner)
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
		now, found := util.BinaryPath(updated, candidate.bin, string(facts.Os))
		if found {
			c.say(fmt.Sprintf("  ok      %s  (%s)", candidate.bin, now))
		} else {
			c.say(fmt.Sprintf("  %s still not on PATH - open a new shell and re-run orch setup", candidate.bin))
		}
	}
	return wire.SetupInstallResult{Lines: c.lines}, nil
}

// planShimInstall is how setup installs an adapter's integration: invoke the adapter's shim role, or answer that the
// environment has none. Exactly one of the two results is set.
func planShimInstall(adapter types.AgentAdapter) (types.ShimRole, *types.ShimBoundaryAnswer) {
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
func installAdapterShims(orchDir types.OrchDir, settings types.OrchSettings, logger types.Logger, packageRoot string, book *presence.Book, adapterIDs []types.AdapterId, copyBins bool, say Say) ([]string, error) {
	gaps := []string{}
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(id, packageRoot, book)
		if err != nil {
			return nil, err
		}
		role, answer := planShimInstall(adapter)
		if role == nil {
			logger.Warn("setup.shim-unavailable", orchlog.Text("adapter", string(id)), orchlog.Text("reason", answer.Reason))
			say("  ANSWER " + answer.Text)
			gaps = append(gaps, answer.Text)
			continue
		}
		if err := role.InstallShim(orchDir, settings, logger, &types.ShimInstallOpts{Copy: orchd.Some(copyBins)}); err != nil {
			message := err.Error()
			gap := fmt.Sprintf("%s: integration install failed - %s", id, message)
			logger.Warn("setup.shim-install-failed", orchlog.Text("adapter", string(id)), orchlog.Text("error", message))
			say("  WARNING " + gap)
			gaps = append(gaps, gap)
		}
	}
	return gaps, nil
}

// alignEntrypointToRuntime points the installed entrypoint at the runtime just recorded. Without this a deno or bun
// install ends setup with a failing runtime check and a fix to run by hand, because the build that produced the
// entrypoint predates the choice.
func alignEntrypointToRuntime(facts HostFacts, getenv func(string) string, runtimeValue orchd.OrchRuntime, say Say) {
	entrypoint, found := util.BinaryPath(getenv, "orch", string(facts.Os))
	if !found {
		return
	}
	target, err := filepath.EvalSymlinks(entrypoint)
	if err != nil {
		// A dangling link is doctor's to report; leave it alone rather than write through it.
		return
	}
	if current := doctor.ShebangRuntime(target); current.Set && current.Value == runtimeValue {
		return
	}
	if err := doctor.WriteShebangRuntime(target, runtimeValue); err != nil {
		say(fmt.Sprintf("  could not point %s at %s: %s. Re-run setup as the owner of that file, or choose runtime node.", target, runtimeValue, err.Error()))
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
		say(fmt.Sprintf("  could not replace stale %s at %s: %s", bin.name, bin.resolved, err.Error()))
		return
	}
	say(fmt.Sprintf("  replaced stale bin %s  (%s)", bin.name, bin.resolved))
}

// wireBinaries wires the orch and orch-ding bins onto PATH (the repo-clone case; `bun add -g` already links bins).
func wireBinaries(facts HostFacts, getenv func(string) string, pkgRoot string, copyBins bool, say Say) error {
	say("bins:")
	binDir := filepath.Join(shared.HomeDir(getenv), ".local", "bin")
	bins := []util.Binary{util.BinaryOrch, util.BinaryDing}
	for _, binary := range bins {
		name := string(binary)
		resolved, found := util.BinaryPath(getenv, name, string(facts.Os))
		packageBin, err := util.Sibling(binary)
		if err != nil {
			return err
		}
		if found {
			repointBin(binOnPath{name: name, resolved: resolved, packageBin: packageBin}, pkgRoot, copyBins, say)
			continue
		}
		if err := linkBin(packageBin, filepath.Join(binDir, name), copyBins, say); err != nil {
			return err
		}
	}
	return nil
}

// diagnoseAdapters validates each selected, installed adapter through its own provider port.
func diagnoseAdapters(orchDir types.OrchDir, settings types.OrchSettings, logger types.Logger, packageRoot string, book *presence.Book, adapterIDs []types.AdapterId, say Say) error {
	for _, id := range adapterIDs {
		adapter, err := adapters.ResolveAdapter(id, packageRoot, book)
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
func smokeBlocker(facts HostFacts, ctx context.Context, backends *registry.Registry, getenv func(string) string, settings types.OrchSettings) *string {
	backend, found := backends.GetBackendOffering(types.StdioKindNone)
	if !found {
		return stringPtr("headless backend is unavailable here")
	}
	available, err := backend.IsAvailable(ctx)
	if err != nil || !available {
		return stringPtr("headless backend is unavailable here")
	}
	adapter := settings.Defaults.Adapter.Pointer()
	if adapter == nil {
		return stringPtr("no default harness is recorded")
	}
	if !util.BinaryOnPath(getenv, string(*adapter), string(facts.Os)) {
		return stringPtr(fmt.Sprintf("%s is not on PATH", *adapter))
	}
	return nil
}

// SetupIntegrate answers setup-integrate: each harness's integration, orch's bins, the entrypoint's runtime, then each
// integration's own diagnosis. It reads settings.json as setup just recorded it. pkgRoot is the installed orch package.
func SetupIntegrate(facts HostFacts, ctx context.Context, backends *registry.Registry, getenv func(string) string, services types.DaemonServices, book *presence.Book, params wire.SetupIntegrateParams, pkgRoot string) (wire.SetupIntegrateResult, error) {
	c := newCollector()
	record, err := services.Settings.Reload()
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	if record == nil {
		return wire.SetupIntegrateResult{}, fmt.Errorf("setup recorded no settings in %s", services.Settings.File())
	}
	settings, err := services.GlobalSettings()
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	gaps, err := installAdapterShims(services.OrchDir, settings, services.Logger, pkgRoot, book, params.Adapters, params.Copy, c.say)
	if err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	if err := wireBinaries(facts, getenv, pkgRoot, params.Copy, c.say); err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	alignEntrypointToRuntime(facts, getenv, params.Runtime, c.say)
	if err := diagnoseAdapters(services.OrchDir, settings, services.Logger, pkgRoot, book, params.Adapters, c.say); err != nil {
		return wire.SetupIntegrateResult{}, err
	}
	return wire.SetupIntegrateResult{Lines: c.lines, Gaps: gaps, SmokeBlocker: orchd.OfPointer(smokeBlocker(facts, ctx, backends, getenv, settings))}, nil
}
