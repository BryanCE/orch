package index

import (
	"context"
	"fmt"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/assets"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/smoke"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// unreadableSettingsSuffix names the copy an unreadable settings file is moved aside to.
const unreadableSettingsSuffix = "invalid"

// confirm asks a yes or no question through the prompter. A cancelled prompt answers no.
func confirm(ctx context.Context, prompter setup.Prompter, message string, initial bool) (bool, error) {
	start := "no"
	if initial {
		start = "yes"
	}
	options := []setup.PromptOption{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}
	answer, err := setup.PromptSelect(ctx, prompter, message, options, &start)
	if err != nil {
		return false, err
	}
	return answer != nil && *answer == "yes", nil
}

// promptConfirm is the confirm-to-record prompt, defaulting to NO: a cancelled or declined prompt records nothing.
func promptConfirm(ctx context.Context, prompter setup.Prompter, message string) (bool, error) {
	return confirm(ctx, prompter, message, false)
}

// askSkillsConsent asks whether orch may install its packaged skills, defaulting to YES. Writing the store and linking a harness directory into it is the user's call, so a declined or cancelled prompt records the refusal rather than installing anyway.
func askSkillsConsent(ctx context.Context, prompter setup.Prompter, roots setup.SkillRoots, recorded bool) (bool, error) {
	linked := ""
	if len(roots.Link) > 0 {
		linked = ", linked into " + strings.Join(roots.Link, " and ")
	}
	message := fmt.Sprintf("Install orch's skills (%s) into %s%s?", strings.Join(setup.PackagedSkillNames(assets.Files), ", "), roots.Store, linked)
	return confirm(ctx, prompter, message, recorded)
}

// offerSkills resolves skills consent from --skills/--no-skills, the prompt, or what is already recorded, then writes the store and its harness links when allowed.
func offerSkills(
	ctx context.Context,
	out *output.Output,
	reg *settings.Registry,
	services types.Services,
	forced orchd.Optional[bool],
	interactive bool,
	ask func(context.Context, setup.SkillRoots, bool) (bool, error),
) error {
	// A build that packaged no skills has nothing to consent to; asking would offer an
	// empty list and then write nothing.
	if len(setup.PackagedSkillNames(assets.Files)) == 0 {
		return nil
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	roots := setup.SkillRoots{Store: current.Skills.Store, Link: current.Skills.Link}
	var install bool
	switch {
	case forced.Set:
		install = forced.Value
	case interactive:
		install, err = ask(ctx, roots, current.Skills.Install)
		if err != nil {
			return err
		}
	default:
		install = current.Skills.Install
	}
	if err := settings.WriteSettingsSkills(ctx, reg, services.Settings, settings.SkillsUpdate{Install: install}); err != nil {
		return err
	}
	out.Print("Skills:\n")
	if !install {
		out.Print("  not installed - turn it back on with: orch settings skills --skills\n")
		return nil
	}
	placements, err := setup.InstallSkills(services.Getenv, roots, assets.Files)
	if err != nil {
		return err
	}
	for _, placed := range placements {
		out.Print("  " + setup.DescribeSkillPlacement(placed) + "\n")
	}
	return nil
}

// offerReapMalformedRecords surfaces the reapable malformed presence records the closing doctor pass found and, on a TTY, offers to reap them (default: keep), so setup resolves what it can rather than reporting it as a post-setup failure (11.2). Non-interactive runs report only. orchd reaps them, through the check's own fix. It returns the doctor pass after the reap, or nil when nothing was reaped.
func offerReapMalformedRecords(
	ctx context.Context,
	out *output.Output,
	services types.Services,
	results []orchd.CheckFinding,
	interactive bool,
	askConfirm func(count int) (bool, error),
) ([]orchd.CheckFinding, error) {
	var malformed *orchd.CheckFinding
	for i := range results {
		if results[i].Id == "malformed-presence" {
			malformed = &results[i]
			break
		}
	}
	if malformed == nil || len(malformed.IgnoredRecords) == 0 {
		return nil, nil
	}
	records := malformed.IgnoredRecords
	lines := make([]string, len(records))
	for i, record := range records {
		lines[i] = fmt.Sprintf("  - %s: %s", record.Path, record.Reason)
	}
	out.Print(fmt.Sprintf("Malformed presence records (%d):\n\n", len(records)) + strings.Join(lines, "\n"))
	reap := false
	if interactive {
		answer, err := askConfirm(len(records))
		if err != nil {
			return nil, err
		}
		reap = answer
	}
	if !reap {
		out.Print("  kept - orch clean can reap them later\n")
		return nil, nil
	}
	project := util.ProjectRoot(services.Getenv, workingDirectory())
	after, err := commands.AskDoctor(ctx, out, commands.DaemonClientOf(services), wire.DoctorParams{Fix: true, Only: []string{malformed.Id}, Project: project})
	if err != nil {
		return nil, err
	}
	out.Print("  reaped " + util.CountOf(float64(len(records)), "record") + "\n")
	return after.Results, nil
}

// workingDirectory is the process's working directory, or empty when it cannot be read.
func workingDirectory() string {
	directory, err := os.Getwd()
	if err != nil {
		return ""
	}
	return directory
}

// printLines prints the lines orchd wrote for one setup step.
func printLines(out *output.Output, lines []string) {
	for _, line := range lines {
		out.Print(line + "\n")
	}
}

func initializeSetup(ctx context.Context, out *output.Output, reg *settings.Registry, options composition.SetupOptions, services types.Services) error {
	// Before the first prompt: the model step reads what orchd's catalogues hold, so a refresh
	// asks every harness again now instead of stalling that step.
	if options.Refresh {
		machineMs := commands.MachineMs(commands.DaemonClientOf(services))
		if _, err := commands.AskDaemon(ctx, out, commands.DaemonClientOf(services), wire.CatalogueRefreshCall(wire.CatalogueRefreshParams{}), &machineMs); err != nil {
			return err
		}
	}
	if options.Interactive {
		setup.SetupIntro()
	}

	// A reinstall moves the person forward onto the current shape: every key this build cannot read
	// is renamed, set, or dropped to its default, and everything it can read stays. Only a file no
	// repair can mend (bad JSON) is moved aside so re-recording can proceed.
	repair, err := settings.AutomaticSettingsRepair(ctx, reg, services.Settings)
	if err != nil {
		return err
	}
	if repair != nil {
		if err := repair.Apply(); err != nil {
			out.Print("  could not repair settings.json: " + err.Error() + "\n")
		} else {
			var changes strings.Builder
			for _, change := range repair.Changes {
				changes.WriteString("    " + change + "\n")
			}
			out.Print("  repaired settings.json for this orch:\n" + changes.String())
		}
	}
	reaped, err := settings.ReapUnreadableSettings(reg, services.OrchDir, unreadableSettingsSuffix)
	if err != nil {
		return err
	}
	if reaped.Value != "" {
		out.Print("  previous settings.json was unreadable (older schema or invalid values) - moved aside to " + reaped.Value + ", re-recording from scratch\n")
	}
	return nil
}

// installPrerequisites probes the selected providers' binaries in orchd, then has it install the chosen missing ones: all with --install, none with --no-install, else the multiselect on a TTY. It returns false only when that multiselect is cancelled, so the caller can abort.
func installPrerequisites(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, selected composition.SetupComposition, options composition.SetupOptions, prompter setup.Prompter) (bool, error) {
	out.Print("Prerequisites:\n")
	client := commands.DaemonClientOf(services)
	machineMs := commands.MachineMs(client)
	probe, err := commands.AskDaemon(ctx, out, client, wire.SetupPrerequisitesCall(wire.SetupPrerequisitesParams{Adapters: selected.Adapters, Backends: selected.Backends}), &machineMs)
	if err != nil {
		return false, err
	}
	printLines(out, probe.Lines)
	if err := linkPrerequisiteSkills(ctx, reg, services, probe.SkillDirs); err != nil {
		return false, err
	}
	missing := make([]setup.InstallChoice, len(probe.Missing))
	for i, entry := range probe.Missing {
		missing[i] = setup.InstallChoice{Bin: entry.Bin, Cmd: entry.Cmd}
	}
	bins, proceed, err := chooseInstallBins(ctx, out, prompter, options, missing)
	if err != nil || !proceed {
		return false, err
	}
	if len(bins) == 0 {
		return true, nil
	}
	installed, err := commands.AskDaemon(ctx, out, client, wire.SetupInstallCall(wire.SetupInstallParams{Adapters: selected.Adapters, Backends: selected.Backends, Bins: bins}), &machineMs)
	if err != nil {
		return false, err
	}
	printLines(out, installed.Lines)
	return true, nil
}

// linkPrerequisiteSkills records the skill directories the probe found, when no skill link is recorded yet.
func linkPrerequisiteSkills(ctx context.Context, reg *settings.Registry, services types.Services, skillDirs []string) error {
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	if len(current.Skills.Link) != 0 || len(skillDirs) == 0 {
		return nil
	}
	return reg.WriteRegisteredSetting(ctx, services.Settings, "skills.link", types.MultiValue(skillDirs))
}

// chooseInstallBins picks the missing binaries to install: all with --install, none with --no-install, else the multiselect on a TTY. proceed is false only when that multiselect is cancelled.
func chooseInstallBins(ctx context.Context, out *output.Output, prompter setup.Prompter, options composition.SetupOptions, missing []setup.InstallChoice) (bins []string, proceed bool, err error) {
	switch {
	case options.Install.Set && options.Install.Value:
		return missingBins(missing), true, nil
	case len(missing) > 0 && !options.Install.Set && options.Interactive:
		return pickInstalls(ctx, out, prompter, missing)
	default:
		printInstallHints(out, missing)
		return nil, true, nil
	}
}

func missingBins(missing []setup.InstallChoice) []string {
	var bins []string
	for _, entry := range missing {
		bins = append(bins, entry.Bin)
	}
	return bins
}

// pickInstalls asks which missing binaries to install and notes each one skipped. proceed is false when the multiselect is cancelled.
func pickInstalls(ctx context.Context, out *output.Output, prompter setup.Prompter, missing []setup.InstallChoice) (bins []string, proceed bool, err error) {
	picked, err := setup.ChooseInstalls(ctx, prompter, missing)
	if err != nil {
		return nil, false, err
	}
	if picked == nil {
		return nil, false, nil
	}
	for _, entry := range missing {
		if !slices.Contains(picked, entry.Bin) {
			out.Print(fmt.Sprintf("  skipped %s - install later with: %s\n", entry.Bin, entry.Cmd))
		}
	}
	return picked, true, nil
}

func printInstallHints(out *output.Output, missing []setup.InstallChoice) {
	for _, entry := range missing {
		out.Print(fmt.Sprintf("  install %s: %s\n", entry.Bin, entry.Cmd))
	}
}

// integration is what integrating left undone: the gaps, and why a smoke cannot run here.
type integration struct {
	Gaps         []string
	SmokeBlocker orchd.Optional[string]
}

func installSetupComposition(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, selected composition.SetupComposition, options composition.SetupOptions, prompter setup.Prompter) (*integration, error) {
	if err := composition.RecordComposition(ctx, reg, services.Settings, selected.Runtime, selected.Adapters, selected.DefaultAdapter, selected.Backends, selected.DefaultBackend, selected.Models); err != nil {
		return nil, err
	}
	proceed, err := installPrerequisites(ctx, out, reg, services, selected, options, prompter)
	if err != nil {
		return nil, err
	}
	if !proceed {
		return nil, nil
	}
	machineMs := commands.MachineMs(commands.DaemonClientOf(services))
	integrated, err := commands.AskDaemon(ctx, out, commands.DaemonClientOf(services), wire.SetupIntegrateCall(wire.SetupIntegrateParams{Adapters: selected.Adapters, Runtime: selected.Runtime, Copy: options.Copy}), &machineMs)
	if err != nil {
		return nil, err
	}
	printLines(out, integrated.Lines)
	ask := func(ctx context.Context, roots setup.SkillRoots, recorded bool) (bool, error) {
		return askSkillsConsent(ctx, prompter, roots, recorded)
	}
	if err := offerSkills(ctx, out, reg, services, options.Skills, options.Interactive, ask); err != nil {
		return nil, err
	}
	// Notifier configuration is an interactive-only step; --yes / non-interactive adds nothing.
	if options.Interactive {
		if err := configureNotifiers(ctx, out, reg, services, prompter); err != nil {
			return nil, err
		}
	}
	return &integration{Gaps: integrated.Gaps, SmokeBlocker: integrated.SmokeBlocker}, nil
}

func runDoctorPass(ctx context.Context, out *output.Output, services types.Services, interactive bool, prompter setup.Prompter) error {
	out.Print("Running doctor checks...\n")
	project := util.ProjectRoot(services.Getenv, workingDirectory())
	pass, err := commands.AskDoctor(ctx, out, commands.DaemonClientOf(services), wire.DoctorParams{Fix: false, Project: project})
	if err != nil {
		return err
	}
	results := pass.Results
	// Re-run after a reap so the passed/total count reflects the reaped records, not the pre-reap state.
	reaped, err := offerReapMalformedRecords(ctx, out, services, results, interactive, func(count int) (bool, error) {
		return promptConfirm(ctx, prompter, "Reap "+util.CountOf(float64(count), "malformed presence record")+" now?")
	})
	if err != nil {
		return err
	}
	if reaped != nil {
		results = reaped
	}
	passed := 0
	for _, result := range results {
		if string(result.Status) == "ok" || string(result.Status) == "skip" {
			passed++
		}
	}
	out.Print(fmt.Sprintf("Doctor: %d/%d checks passed\n", passed, len(results)))
	return nil
}

func finishSetup(ctx context.Context, out *output.Output, services types.Services, options composition.SetupOptions, integration integration) error {
	if len(integration.Gaps) > 0 {
		lines := make([]string, len(integration.Gaps))
		for i, gap := range integration.Gaps {
			lines[i] = "  - " + gap
		}
		out.Print("Setup incomplete:\n" + strings.Join(lines, "\n") + "\n")
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	// The smoke spawns a real agent and spends real tokens, so it runs only when asked for.
	if options.Smoke {
		if integration.SmokeBlocker.Set && integration.SmokeBlocker.Value != "" {
			out.Print("Smoke test skipped - " + integration.SmokeBlocker.Value + ".\n")
		} else {
			out.Print("Smoke test - verifying orch can deliver work (headless spawn on a prompt + result)...")
			if _, err := smoke.RunSetupSmoke(ctx, out, services.Getenv, services, workingDirectory(), types.SmokeSteps{}); err != nil {
				return err
			}
		}
	}
	doneMessage := "Done. Try: orch spawn <name>... --tab <tab>"
	if options.Interactive {
		if err := setup.SetupOutro(out, doneMessage); err != nil {
			return err
		}
	} else {
		out.Print(doneMessage + "\n")
	}
	return nil
}

// cmdSetup is the onboarding wizard: record the composition, then have orchd install prerequisites and adapter shims and wire bins, then run a closing doctor pass. The prompts are the CLI's; every step that acts on this machine runs in orchd.
func cmdSetup(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, args []string, prompter setup.Prompter, stdinIsTTY bool) error {
	invocation, err := commands.ParseCommand("setup", args)
	if err != nil {
		return err
	}
	if len(invocation.Positional) > 0 {
		return usageError(invocation, "orch setup takes no arguments, got "+strings.Join(invocation.Positional, " "))
	}
	options := composition.ParseSetupOptions(invocation.Flags, stdinIsTTY)
	if err := initializeSetup(ctx, out, reg, options, services); err != nil {
		return err
	}

	// CurrentOrNull: setup is the command that writes settings.json, so an absent file is the
	// normal first-run state here, never a refusal.
	current, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	probes := commands.SetupProbes(out, commands.DaemonClientOf(services), orchd.Optional[string]{})
	selected, err := composition.ResolveSetupComposition(ctx, prompter, current, probes, options)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}
	integration, err := installSetupComposition(ctx, out, reg, services, *selected, options, prompter)
	if err != nil {
		return err
	}
	if integration == nil {
		return nil
	}

	if err := runDoctorPass(ctx, out, services, options.Interactive, prompter); err != nil {
		return err
	}
	return finishSetup(ctx, out, services, options, *integration)
}

// configureNotifiers is the interactive notifier onboarding: probe all notifiers in orchd, pick a set, collect each one's declared fields, and persist them as settings.json notify entries. A cancel skips the step.
func configureNotifiers(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, prompter setup.Prompter) error {
	machineMs := commands.MachineMs(commands.DaemonClientOf(services))
	probe, err := commands.AskDaemon(ctx, out, commands.DaemonClientOf(services), wire.NotifierProbeCall(wire.NotifierProbeParams{}), &machineMs)
	if err != nil {
		return err
	}
	choices := probe.Choices
	if len(choices) == 0 {
		return nil
	}
	picked, err := setup.SelectNotifiers(ctx, prompter, choices)
	if err != nil {
		return err
	}
	if len(picked) == 0 {
		return nil
	}
	selections := []setup.NotifierSelection{}
	for _, id := range picked {
		choice := findNotifierChoice(choices, id)
		if choice == nil || !choice.Available {
			continue
		}
		selection, cancelled, err := promptNotifierSelection(ctx, prompter, id, choice)
		if err != nil {
			return err
		}
		if cancelled {
			return nil // cancel skips the whole notifier step
		}
		selections = append(selections, selection)
	}
	return recordNotifierEntries(ctx, out, reg, services, selections)
}

// findNotifierChoice returns the probed choice with the given id, or nil when there is none.
func findNotifierChoice(choices []orchd.NotifierChoice, id string) *orchd.NotifierChoice {
	for i := range choices {
		if choices[i].Id == id {
			return &choices[i]
		}
	}
	return nil
}

// promptNotifierSelection asks for each field the notifier declares. cancelled is true when any field prompt is cancelled.
func promptNotifierSelection(ctx context.Context, prompter setup.Prompter, id string, choice *orchd.NotifierChoice) (selection setup.NotifierSelection, cancelled bool, err error) {
	config := setup.NotifierConfig{Fields: map[string]setup.FieldAnswer{}}
	fields := verbs.NotifierFields(choice)
	for _, field := range fields {
		label := field.Label
		if label == "" {
			label = field.Name
		}
		answer, err := setup.PromptText(ctx, prompter, id+": "+label, nil)
		if err != nil {
			return setup.NotifierSelection{}, false, err
		}
		if !answer.Set {
			return setup.NotifierSelection{}, true, nil
		}
		// Keep command strings in settings; the notifier router normalizes them at delivery time.
		config.Fields[field.Name] = setup.FieldAnswer{Line: answer.Value}
	}
	return setup.NotifierSelection{ID: types.NotifySinkId(id), RequiredFields: fields, Config: config}, false, nil
}

// recordNotifierEntries builds the notify entries from the selections, warns about any missing required fields, and writes the complete ones to settings.json.
func recordNotifierEntries(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, selections []setup.NotifierSelection) error {
	built := setup.BuildSelectedNotifyEntries(selections)
	for _, failure := range built.Errors {
		joined := strings.Join(failure.Missing, ", ")
		services.Logger.Warn("setup.notifier-missing-fields", orchlog.Text("notifier", string(failure.ID)), orchlog.Text("missing", joined))
		out.Print(fmt.Sprintf("  notifier %s: missing required fields - %s\n", failure.ID, joined))
	}
	if len(built.Entries) > 0 {
		if err := verbs.WriteNotifyEntryEdit(ctx, reg, nil, services.Settings, built.Entries, true); err != nil {
			return err
		}
		ids := make([]string, len(built.Entries))
		for i, entry := range built.Entries {
			ids[i] = string(entry.ID)
		}
		out.Print(fmt.Sprintf("  recorded %d notifier(s): %s\n", len(built.Entries), strings.Join(ids, ", ")))
	}
	return nil
}

// setupRequiredMessage is the plain-language line for a command that needs a recorded setup when there is no TTY to walk the wizard on. It names what is missing, the file, and the exact command that fixes it: a refusal to proceed is communicated, never thrown as a stack trace.
func setupRequiredMessage(orchDir types.OrchDir) string {
	// The accepted ids are compile-time constants, so the message lists them rather than printing
	// <id> and leaving the reader to go find them.
	adapters := make([]string, len(orchd.AdapterIdValues))
	for i, id := range orchd.AdapterIdValues {
		adapters[i] = string(id)
	}
	backends := make([]string, len(orchd.BackendIdValues))
	for i, id := range orchd.BackendIdValues {
		backends[i] = string(id)
	}
	runtimeValues := orchd.OrchRuntimeValues
	runtimes := make([]string, len(runtimeValues))
	for i, id := range runtimeValues {
		runtimes[i] = string(id)
	}
	return fmt.Sprintf("orch is not set up yet - no harness/backend recorded in %s.\n", settings.SettingsPath(string(orchDir))) +
		"Run: orch setup\n" +
		fmt.Sprintf("Non-interactive: orch setup --yes --harness <%s> ", strings.Join(adapters, "|")) +
		fmt.Sprintf("--plexer <%s> [--runtime %s]", strings.Join(backends, "|"), strings.Join(runtimes, "|"))
}

// runFirstTimeSetup walks the first run through the setup wizard, then dispatches the original command via the injected dispatcher.
func runFirstTimeSetup(ctx context.Context, out *output.Output, reg *settings.Registry, services types.Services, argv []string, dispatch func(argv []string) int, prompter setup.Prompter, stdinIsTTY bool) error {
	out.Print("First run - no harness/backend recorded yet, walking through setup.\n\n")
	if err := cmdSetup(ctx, out, reg, services, []string{}, prompter, stdinIsTTY); err != nil {
		return err
	}
	// A cancelled wizard records nothing, so the original command must not run.
	// Returning the status lets the command boundary unwind and flush the wizard's output.
	current, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	if composition.CompositionUnrecorded(current) {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	if code := dispatch(argv); code != orchd.ExitCodeSuccess {
		return commands.ExitStatus(code)
	}
	return nil
}
