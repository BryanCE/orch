package index

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	orchruntime "github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/smoke"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// packageRoot is the installed package directory, or empty when it cannot be found.
// unreadableSettingsSuffix names the copy an unreadable settings file is moved aside to.
const unreadableSettingsSuffix = "invalid"

func packageRoot() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	root, err := util.PackageRoot(executable)
	if err != nil {
		return ""
	}
	return root
}

// confirm asks a yes or no question through the prompter. A cancelled prompt answers no.
func confirm(prompter setup.Prompter, message string, initial bool) (bool, error) {
	start := "no"
	if initial {
		start = "yes"
	}
	options := []setup.PromptOption{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}
	answer, err := setup.PromptSelect(prompter, message, options, &start)
	if err != nil {
		return false, err
	}
	return answer != nil && *answer == "yes", nil
}

// promptConfirm is the confirm-to-record prompt, defaulting to NO: a cancelled or declined prompt records nothing.
func promptConfirm(prompter setup.Prompter, message string) (bool, error) {
	return confirm(prompter, message, false)
}

// askSkillsConsent asks whether orch may install its packaged skills, defaulting to YES. Writing the store and linking a harness directory into it is the user's call, so a declined or cancelled prompt records the refusal rather than installing anyway.
func askSkillsConsent(prompter setup.Prompter, roots setup.SkillRoots, recorded bool) (bool, error) {
	linked := ""
	if len(roots.Link) > 0 {
		linked = ", linked into " + strings.Join(roots.Link, " and ")
	}
	message := fmt.Sprintf("Install orch's skills (%s) into %s%s?", strings.Join(setup.PackagedSkillNames(packageRoot()), ", "), roots.Store, linked)
	return confirm(prompter, message, recorded)
}

// OfferSkills resolves skills consent from --skills/--no-skills, the prompt, or what is already recorded, then writes the store and its harness links when allowed.
func OfferSkills(
	ctx context.Context,
	services types.Services,
	forced *bool,
	interactive bool,
	ask func(roots setup.SkillRoots, recorded bool) (bool, error),
) error {
	// A build that packaged no skills has nothing to consent to; asking would offer an
	// empty list and then write nothing.
	if len(setup.PackagedSkillNames(packageRoot())) == 0 {
		return nil
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	roots := setup.SkillRoots{Store: current.Skills.Store, Link: current.Skills.Link}
	var install bool
	switch {
	case forced != nil:
		install = *forced
	case interactive:
		install, err = ask(roots, current.Skills.Install)
		if err != nil {
			return err
		}
	default:
		install = current.Skills.Install
	}
	if err := settings.WriteSettingsSkills(ctx, services.Settings, settings.SkillsUpdate{Install: install}); err != nil {
		return err
	}
	commands.Stdout.Write([]byte("Skills:\n"))
	if !install {
		commands.Stdout.Write([]byte("  not installed - turn it back on with: orch settings skills --skills\n"))
		return nil
	}
	placements, err := setup.InstallSkills(os.Getenv, roots, packageRoot())
	if err != nil {
		return err
	}
	for _, placed := range placements {
		commands.Stdout.Write([]byte("  " + setup.DescribeSkillPlacement(placed) + "\n"))
	}
	return nil
}

// OfferReapMalformedRecords surfaces the reapable malformed presence records the closing doctor pass found and, on a TTY, offers to reap them (default: keep), so setup resolves what it can rather than reporting it as a post-setup failure (11.2). Non-interactive runs report only. orchd reaps them, through the check's own fix. It returns the doctor pass after the reap, or nil when nothing was reaped.
func OfferReapMalformedRecords(
	ctx context.Context,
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
	if malformed == nil || malformed.IgnoredRecords == nil || len(*malformed.IgnoredRecords) == 0 {
		return nil, nil
	}
	records := *malformed.IgnoredRecords
	lines := make([]string, len(records))
	for i, record := range records {
		lines[i] = fmt.Sprintf("  - %s: %s", record.Path, record.Reason)
	}
	commands.Stdout.Write([]byte(fmt.Sprintf("Malformed presence records (%d):\n", len(records)) + strings.Join(lines, "\n") + "\n"))
	reap := false
	if interactive {
		answer, err := askConfirm(len(records))
		if err != nil {
			return nil, err
		}
		reap = answer
	}
	if !reap {
		commands.Stdout.Write([]byte("  kept - orch clean can reap them later\n"))
		return nil, nil
	}
	project := util.ProjectRoot(os.Getenv, workingDirectory())
	after, err := commands.AskDoctor(ctx, commands.DaemonClientOf(services), wire.DoctorParams{Fix: true, Only: []string{malformed.Id}, Project: project})
	if err != nil {
		return nil, err
	}
	commands.Stdout.Write([]byte("  reaped " + util.CountOf(float64(len(records)), "record") + "\n"))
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
func printLines(lines []string) {
	for _, line := range lines {
		commands.Stdout.Write([]byte(line + "\n"))
	}
}

func initializeSetup(ctx context.Context, options composition.SetupOptions, services types.Services) error {
	// Before the first prompt: the model step reads what orchd's catalogues hold, so a refresh
	// asks every harness again now instead of stalling that step.
	if options.Refresh {
		machineMs := commands.TimeoutMs(commands.DaemonClientOf(services), "machine_ms")
		if _, err := commands.AskDaemon[wire.CatalogueRefreshResult](ctx, commands.DaemonClientOf(services), "catalogue-refresh", map[string]any{"host": nil}, &machineMs); err != nil {
			return err
		}
	}
	if options.Interactive {
		setup.SetupIntro()
	}

	// A reinstall moves the person forward onto the current shape: every key this build cannot read
	// is renamed, set, or dropped to its default, and everything it can read stays. Only a file no
	// repair can mend (bad JSON) is moved aside so re-recording can proceed.
	repair, err := settings.AutomaticSettingsRepair(services.Settings)
	if err != nil {
		return err
	}
	if repair != nil {
		if err := repair.Apply(); err != nil {
			commands.Stdout.Write([]byte("  could not repair settings.json: " + util.ErrorMessage(err) + "\n"))
		} else {
			var changes strings.Builder
			for _, change := range repair.Changes {
				changes.WriteString("    " + change + "\n")
			}
			commands.Stdout.Write([]byte("  repaired settings.json for this orch:\n" + changes.String()))
		}
	}
	reaped, err := settings.ReapUnreadableSettings(services.OrchDir, unreadableSettingsSuffix)
	if err != nil {
		return err
	}
	if reaped != nil && *reaped != "" {
		commands.Stdout.Write([]byte("  previous settings.json was unreadable (older schema or invalid values) - moved aside to " + *reaped + ", re-recording from scratch\n"))
	}
	return nil
}

// installPrerequisites probes the selected providers' binaries in orchd, then has it install the chosen missing ones: all with --install, none with --no-install, else the multiselect on a TTY. It returns false only when that multiselect is cancelled, so the caller can abort.
func installPrerequisites(ctx context.Context, services types.Services, selected composition.SetupComposition, options composition.SetupOptions, prompter setup.Prompter) (bool, error) {
	commands.Stdout.Write([]byte("Prerequisites:\n"))
	client := commands.DaemonClientOf(services)
	machineMs := commands.TimeoutMs(client, "machine_ms")
	probe, err := commands.AskDaemon[wire.SetupPrerequisitesResult](ctx, client, "setup-prerequisites", map[string]any{"adapters": selected.Adapters, "backends": selected.Backends}, &machineMs)
	if err != nil {
		return false, err
	}
	printLines(probe.Lines)
	missing, skillDirs := probe.Missing, probe.SkillDirs
	current, err := services.Settings.Current()
	if err != nil {
		return false, err
	}
	if len(current.Skills.Link) == 0 && len(skillDirs) > 0 {
		if err := settings.WriteRegisteredSetting(services.Settings, "skills.link", skillDirs); err != nil {
			return false, err
		}
	}
	var bins []string
	switch {
	case options.Install != nil && *options.Install:
		for _, entry := range missing {
			bins = append(bins, entry.Bin)
		}
	case len(missing) > 0 && options.Install == nil && options.Interactive:
		choices := make([]setup.InstallChoice, len(missing))
		for i, entry := range missing {
			choices[i] = setup.InstallChoice{Bin: entry.Bin, Cmd: entry.Cmd}
		}
		picked, err := setup.ChooseInstalls(prompter, choices)
		if err != nil {
			return false, err
		}
		if picked == nil {
			return false, nil
		}
		for _, entry := range missing {
			if !contains(picked, entry.Bin) {
				commands.Stdout.Write([]byte(fmt.Sprintf("  skipped %s - install later with: %s\n", entry.Bin, entry.Cmd)))
			}
		}
		bins = picked
	default:
		for _, entry := range missing {
			commands.Stdout.Write([]byte(fmt.Sprintf("  install %s: %s\n", entry.Bin, entry.Cmd)))
		}
		bins = nil
	}
	if len(bins) == 0 {
		return true, nil
	}
	installed, err := commands.AskDaemon[wire.SetupInstallResult](ctx, client, "setup-install", map[string]any{"adapters": selected.Adapters, "backends": selected.Backends, "bins": bins}, &machineMs)
	if err != nil {
		return false, err
	}
	printLines(installed.Lines)
	return true, nil
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// Integration is what integrating left undone: the gaps, and why a smoke cannot run here.
type Integration struct {
	Gaps         []string
	SmokeBlocker *string
}

func installSetupComposition(ctx context.Context, services types.Services, selected composition.SetupComposition, options composition.SetupOptions, prompter setup.Prompter) (*Integration, error) {
	if err := composition.RecordComposition(ctx, services.Settings, selected.Runtime, selected.Adapters, selected.DefaultAdapter, selected.Backends, selected.DefaultBackend, selected.Models); err != nil {
		return nil, err
	}
	proceed, err := installPrerequisites(ctx, services, selected, options, prompter)
	if err != nil {
		return nil, err
	}
	if !proceed {
		return nil, nil
	}
	machineMs := commands.TimeoutMs(commands.DaemonClientOf(services), "machine_ms")
	integrated, err := commands.AskDaemon[wire.SetupIntegrateResult](ctx, commands.DaemonClientOf(services), "setup-integrate", map[string]any{"adapters": selected.Adapters, "runtime": selected.Runtime, "copy": options.Copy}, &machineMs)
	if err != nil {
		return nil, err
	}
	printLines(integrated.Lines)
	ask := func(roots setup.SkillRoots, recorded bool) (bool, error) {
		return askSkillsConsent(prompter, roots, recorded)
	}
	if err := OfferSkills(ctx, services, options.Skills, options.Interactive, ask); err != nil {
		return nil, err
	}
	// Notifier configuration is an interactive-only step; --yes / non-interactive adds nothing.
	if options.Interactive {
		if err := configureNotifiers(ctx, services, prompter); err != nil {
			return nil, err
		}
	}
	return &Integration{Gaps: integrated.Gaps, SmokeBlocker: integrated.SmokeBlocker}, nil
}

func runDoctorPass(ctx context.Context, services types.Services, interactive bool, prompter setup.Prompter) error {
	commands.Stdout.Write([]byte("Running doctor checks...\n"))
	project := util.ProjectRoot(os.Getenv, workingDirectory())
	pass, err := commands.AskDoctor(ctx, commands.DaemonClientOf(services), wire.DoctorParams{Fix: false, Project: project})
	if err != nil {
		return err
	}
	results := pass.Results
	// Re-run after a reap so the passed/total count reflects the reaped records, not the pre-reap state.
	reaped, err := OfferReapMalformedRecords(ctx, services, results, interactive, func(count int) (bool, error) {
		return promptConfirm(prompter, "Reap "+util.CountOf(float64(count), "malformed presence record")+" now?")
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
	commands.Stdout.Write([]byte(fmt.Sprintf("Doctor: %d/%d checks passed\n", passed, len(results))))
	return nil
}

func finishSetup(ctx context.Context, services types.Services, options composition.SetupOptions, integration Integration) error {
	if len(integration.Gaps) > 0 {
		lines := make([]string, len(integration.Gaps))
		for i, gap := range integration.Gaps {
			lines[i] = "  - " + gap
		}
		commands.Stdout.Write([]byte("Setup incomplete:\n" + strings.Join(lines, "\n") + "\n"))
		commands.ExitCode = 1
		return nil
	}
	// The smoke spawns a real agent and spends real tokens, so it runs only when asked for.
	if options.Smoke {
		if integration.SmokeBlocker != nil && *integration.SmokeBlocker != "" {
			commands.Stdout.Write([]byte("Smoke test skipped - " + *integration.SmokeBlocker + ".\n"))
		} else {
			commands.Stdout.Write([]byte("Smoke test - verifying orch can deliver work (headless spawn on a prompt + result)..."))
			if _, err := smoke.RunSetupSmoke(ctx, os.Getenv, services, workingDirectory(), types.SmokeSteps{}); err != nil {
				return err
			}
		}
	}
	doneMessage := "Done. Try: orch spawn <name>... --tab <tab>"
	if options.Interactive {
		setup.SetupOutro(doneMessage)
	} else {
		commands.Stdout.Write([]byte(doneMessage + "\n"))
	}
	return nil
}

// CmdSetup is the onboarding wizard: record the composition, then have orchd install prerequisites and adapter shims and wire bins, then run a closing doctor pass. The prompts are the CLI's; every step that acts on this machine runs in orchd.
func CmdSetup(ctx context.Context, services types.Services, args []string, prompter setup.Prompter, stdinIsTTY bool) error {
	invocation, err := commands.ParseCommand("setup", args)
	if err != nil {
		return err
	}
	if len(invocation.Positional) > 0 {
		return usageError(invocation, reasonText("orch setup takes no arguments, got "+strings.Join(invocation.Positional, " ")))
	}
	options := composition.ParseSetupOptions(invocation.Flags, stdinIsTTY)
	if err := initializeSetup(ctx, options, services); err != nil {
		return err
	}

	// CurrentOrNull: setup is the command that writes settings.json, so an absent file is the
	// normal first-run state here, never a refusal.
	current, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	probes := commands.SetupProbes(commands.DaemonClientOf(services), nil)
	selected, err := composition.ResolveSetupComposition(ctx, prompter, current, probes, options)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}
	integration, err := installSetupComposition(ctx, services, *selected, options, prompter)
	if err != nil {
		return err
	}
	if integration == nil {
		return nil
	}

	if err := runDoctorPass(ctx, services, options.Interactive, prompter); err != nil {
		return err
	}
	return finishSetup(ctx, services, options, *integration)
}

// configureNotifiers is the interactive notifier onboarding: probe all notifiers in orchd, pick a set, collect each one's declared fields, and persist them as settings.json notify entries. A cancel skips the step.
func configureNotifiers(ctx context.Context, services types.Services, prompter setup.Prompter) error {
	machineMs := commands.TimeoutMs(commands.DaemonClientOf(services), "machine_ms")
	probe, err := commands.AskDaemon[wire.NotifierProbeResult](ctx, commands.DaemonClientOf(services), "notifier-probe", map[string]any{"host": nil}, &machineMs)
	if err != nil {
		return err
	}
	choices := probe.Choices
	if len(choices) == 0 {
		return nil
	}
	picked, err := setup.SelectNotifiers(prompter, choices)
	if err != nil {
		return err
	}
	if len(picked) == 0 {
		return nil
	}
	selections := []setup.NotifierSelection{}
	for _, id := range picked {
		var choice *orchd.NotifierChoice
		for i := range choices {
			if choices[i].Id == id {
				choice = &choices[i]
				break
			}
		}
		if choice == nil || !choice.Available {
			continue
		}
		config := map[string]any{}
		fields := []types.NotifierConfigField{}
		if choice.RequiredFields != nil {
			for _, declared := range *choice.RequiredFields {
				fields = append(fields, types.NotifierConfigField{Name: declared.Name, Label: declared.Label, Description: declared.Description, Secret: declared.Secret})
			}
		}
		for _, field := range fields {
			label := field.Label
			if label == "" {
				label = field.Name
			}
			answer, err := setup.PromptText(prompter, id+": "+label, nil)
			if err != nil {
				return err
			}
			if answer == nil {
				return nil // cancel skips the whole notifier step
			}
			// Keep command strings in settings; the notifier router normalizes them at delivery time.
			config[field.Name] = *answer
		}
		selections = append(selections, setup.NotifierSelection{ID: id, RequiredFields: fields, Config: config})
	}
	result := setup.BuildSelectedNotifyEntries(selections)
	failures, _ := result["errors"].([]map[string]any)
	for _, failure := range failures {
		id, _ := failure["id"].(string)
		missing, _ := failure["missing"].([]string)
		joined := strings.Join(missing, ", ")
		services.Logger.Warn("setup.notifier-missing-fields", orchlog.Fields(map[string]any{"notifier": id, "missing": joined}), nil)
		commands.Stdout.Write([]byte(fmt.Sprintf("  notifier %s: missing required fields - %s\n", id, joined)))
	}
	entries, _ := result["entries"].([]map[string]any)
	if len(entries) > 0 {
		written, err := orchjson.Reshape[[]types.NotifyEntry](entries)
		if err != nil {
			return err
		}
		if err := settings.WriteSettingsNotify(ctx, services.Settings, written); err != nil {
			return err
		}
		ids := make([]string, len(entries))
		for i, entry := range entries {
			ids[i], _ = entry["id"].(string)
		}
		commands.Stdout.Write([]byte(fmt.Sprintf("  recorded %d notifier(s): %s\n", len(entries), strings.Join(ids, ", "))))
	}
	return nil
}

// SetupRequiredMessage is the plain-language line for a command that needs a recorded setup when there is no TTY to walk the wizard on. It names what is missing, the file, and the exact command that fixes it: a refusal to proceed is communicated, never thrown as a stack trace.
func SetupRequiredMessage(orchDir types.OrchDir) string {
	// The accepted ids are compile-time constants, so the message lists them rather than printing
	// <id> and leaving the reader to go find them.
	adapters := make([]string, len(types.ADAPTER_IDS))
	for i, id := range types.ADAPTER_IDS {
		adapters[i] = string(id)
	}
	backends := make([]string, len(types.PlexerIds))
	for i, id := range types.PlexerIds {
		backends[i] = string(id)
	}
	runtimes := make([]string, len(orchruntime.ORCH_RUNTIMES))
	for i, id := range orchruntime.ORCH_RUNTIMES {
		runtimes[i] = string(id)
	}
	return fmt.Sprintf("orch is not set up yet - no harness/backend recorded in %s.\n", settings.SettingsPath(string(orchDir))) +
		"Run: orch setup\n" +
		fmt.Sprintf("Non-interactive: orch setup --yes --harness <%s> ", strings.Join(adapters, "|")) +
		fmt.Sprintf("--plexer <%s> [--runtime %s]", strings.Join(backends, "|"), strings.Join(runtimes, "|"))
}

// RunFirstTimeSetup walks the first run through the setup wizard, then dispatches the original command via the injected dispatcher.
func RunFirstTimeSetup(ctx context.Context, services types.Services, argv []string, dispatch func(argv []string), prompter setup.Prompter, stdinIsTTY bool) error {
	commands.Stdout.Write([]byte("First run - no harness/backend recorded yet, walking through setup.\n\n"))
	if err := CmdSetup(ctx, services, []string{}, prompter, stdinIsTTY); err != nil {
		return err
	}
	// A cancelled wizard records nothing, so the original command must not run.
	// ExitCode, never os.Exit: exiting truncates whatever the
	// wizard already wrote (src/commands/index.ts:272 states the same rule).
	current, err := services.Settings.CurrentOrNull()
	if err != nil {
		return err
	}
	if composition.CompositionUnrecorded(current) {
		commands.ExitCode = 1
		return nil
	}
	dispatch(argv)
	return nil
}
