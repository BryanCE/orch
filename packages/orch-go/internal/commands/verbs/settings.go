package verbs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// unitsOf is a string's length in UTF-16 code units, the way JavaScript counts it.
func unitsOf(text string) int { return len(utf16.Encode([]rune(text))) }

// padUTF16 pads text to width UTF-16 code units, the way JavaScript's padEnd does.
func padUTF16(text string, width int) string {
	if missing := width - unitsOf(text); missing > 0 {
		return text + strings.Repeat(" ", missing)
	}
	return text
}

// quoted is a string as JSON.stringify writes it.
func quoted(text string) string { return strings.TrimSuffix(orchjson.Text(text, false)+"\n", "\n") }

// idStrings is a list of ids as plain strings.
func idStrings[T ~string](ids []T) []string {
	out := make([]string, len(ids))
	for index, id := range ids {
		out[index] = string(id)
	}
	return out
}

func settingsDaemon(services types.Services) types.DaemonClient {
	return types.DaemonClient{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}
}

// currentSettings is the effective settings, or a plain-language exit. A load error (invalid settings, a
// legacy config.toml) must never reach the user as a stack trace or a partial table.
func currentSettings(session *commands.SettingsSession) (types.OrchSettings, error) {
	current, err := session.Shown.Current()
	if err != nil {
		return types.OrchSettings{}, refusal.Die(err.Error())
	}
	return current, nil
}

// hasRawSetting says whether settings.json itself holds a nested setting, so normalized defaults do not claim its provenance.
func hasRawSetting(global types.SettingsManager, keys ...string) (bool, error) {
	text, err := global.Text()
	if err != nil || !text.Set {
		return false, err
	}
	level := json.RawMessage(text.Value)
	for _, key := range keys {
		var record map[string]json.RawMessage
		// Absent or invalid: loadSettings already surfaced any real error before this ran.
		if json.Unmarshal(level, &record) != nil {
			return false, nil
		}
		next, present := record[key]
		if !present {
			return false, nil
		}
		level = next
	}
	return true, nil
}

// save runs one write against the session's files and has orchd write them, or exits with the refusal.
func save(ctx context.Context, session *commands.SettingsSession, write func() error) error {
	if err := session.Save(ctx, write); err != nil {
		return refusal.Die(err.Error())
	}
	return nil
}

// onHost says where a write landed, for its message: the host, when it is not this machine.
func onHost(session *commands.SettingsSession) string {
	if !session.Host.Set {
		return ""
	}
	return " on " + session.Host.Value
}

// modelListRow is one harness's model list as a settings row: its count and specs, or what empty means for it.
func modelListRow(label, harness string, models []string, empty string) string {
	shown := empty
	if len(models) > 0 {
		shown = fmt.Sprintf("%d: %s", len(models), strings.Join(models, ", "))
	}
	return fmt.Sprintf("  %s%s\n", padUTF16(label+" ("+harness+")", 20), shown)
}

func nearestSettingKeys(reg *settings.Registry, key string) string {
	specs := reg.Specs()
	keys := make([]string, len(specs))
	for index, setting := range specs {
		keys[index] = setting.Key
	}
	return strings.Join(settings.NearestKeys(key, keys, 3), ", ")
}

// withoutHost is the args without a --host flag and its value: --host picks whose file the editor opens.
func withoutHost(args []string) []string {
	kept := []string{}
	for index, arg := range args {
		if arg == "--host" || strings.HasPrefix(arg, "--host=") || (index > 0 && args[index-1] == "--host") {
			continue
		}
		kept = append(kept, arg)
	}
	return kept
}

// settingsEditorMode is the editor a call opens on a TTY: editing the global file for a bare call, the
// local file for a bare `--local`. False takes the print path, as every other flag and a pipe do.
func settingsEditorMode(args []string, isTTY bool) (shell.SaveModeKind, bool) {
	if !isTTY {
		return "", false
	}
	editorArgs := withoutHost(args)
	if len(editorArgs) == 0 {
		return shell.SaveModeKindGlobal, true
	}
	if len(editorArgs) == 1 && editorArgs[0] == "--local" {
		return shell.SaveModeKindLocal, true
	}
	return "", false
}

// writableSpec is the registry entry for key, or an exit that names the nearest real keys.
func writableSpec(reg *settings.Registry, key string) (types.SettingSpec, error) {
	for _, setting := range reg.Specs() {
		if setting.Key != key {
			continue
		}
		if setting.Write == nil {
			return types.SettingSpec{}, refusal.Die(key + " is read-only; edit it with orch setup.")
		}
		return setting, nil
	}
	return types.SettingSpec{}, refusal.Die(fmt.Sprintf("Unknown setting %s. Nearest valid keys: %s.", quoted(key), nearestSettingKeys(reg, key)))
}

// projectScopeOf is the project scope a manager writes, when it writes a project's file.
func projectScopeOf(manager types.SettingsManager) (types.ProjectSettingsScope, bool) {
	switch scope := manager.Scope().(type) {
	case types.ProjectSettingsScope:
		return scope, true
	case *types.ProjectSettingsScope:
		return *scope, true
	case types.GlobalSettingsScope, types.ViewSettingsScope:
	}
	return types.ProjectSettingsScope{}, false
}

// projectFileOf is the project file this command shows: its project's, or none for the global file alone.
func projectFileOf(session *commands.SettingsSession) (types.ProjectSettings, error) {
	if session.Local != nil {
		if scope, ok := projectScopeOf(session.Local); ok {
			return settings.ManagedProjectSettings(session.Registry, session.Local, scope)
		}
	}
	return settings.GlobalOnlySettings(session.Global)
}

func requiredLocalManager(session *commands.SettingsSession) (types.SettingsManager, error) {
	if session.Local == nil {
		return nil, refusal.Die("This directory holds the global file, so it has no local file. Drop --local.")
	}
	return session.Local, nil
}

// settingsTarget is the file a write of spec lands in: the global file, or with `--local` this project's file.
func settingsTarget(session *commands.SettingsSession, spec types.SettingSpec, local bool) (types.SettingsManager, error) {
	if !local {
		return session.Global, nil
	}
	if spec.Scope == types.SettingScopeGlobal {
		return nil, refusal.Die(spec.Key + " is global only: it spans every project, so a project file cannot hold it. Drop --local.")
	}
	return requiredLocalManager(session)
}

// allowTarget is the one key allow or disallow names: registered, writable, and not the allow list itself.
func allowTarget(reg *settings.Registry, invocation cli.Invocation) (string, error) {
	if len(invocation.Positional) != 1 {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	key := invocation.Positional[0]
	if _, err := writableSpec(reg, key); err != nil {
		return "", err
	}
	if refused := policy.GuardSettingRefusal(key); refused.Set {
		return "", refusal.Die(refused.Value)
	}
	return key, nil
}

func agentInput(current types.OrchSettings) policy.AgentSettingsInput {
	return policy.AgentSettingsInput{Agents: policy.AgentSettings{WritableSettings: current.Agents.WritableSettings}}
}

func writeAgentWritable(ctx context.Context, session *commands.SettingsSession, keys []string) error {
	if err := save(ctx, session, func() error {
		return session.Registry.WriteRegisteredSetting(session.Global, policy.WritableSettingsKey, types.TextListValue(keys))
	}); err != nil {
		return err
	}
	listed := "(none)"
	if len(keys) > 0 {
		listed = strings.Join(keys, ", ")
	}
	commands.Stdout.Print(fmt.Sprintf("agents may write: %s\n", listed))
	return nil
}

// settingsAgentWritable is `orch settings allow|disallow <key>`: change gives the keys an agent may write after it.
func settingsAgentWritable(ctx context.Context, session *commands.SettingsSession, invocation cli.Invocation, change func(policy.AgentSettingsInput, string) []string) error {
	key, err := allowTarget(session.Registry, invocation)
	if err != nil {
		return err
	}
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	return writeAgentWritable(ctx, session, change(agentInput(current), key))
}

// writeScopeOf is the writable key a set or a clear names, and the file it lands in, labelled.
type writeScopeOf struct {
	spec   types.SettingSpec
	target types.SettingsManager
	where  string
}

// writeScope finds the writable key a set or a clear names, and the file it lands in, labelled. orchd rules on who may write it.
func writeScope(session *commands.SettingsSession, key string, local bool) (writeScopeOf, error) {
	spec, err := writableSpec(session.Registry, key)
	if err != nil {
		return writeScopeOf{}, err
	}
	target, err := settingsTarget(session, spec, local)
	if err != nil {
		return writeScopeOf{}, err
	}
	return writeScopeOf{spec: spec, target: target, where: fmt.Sprintf("%s %s%s", settings.LayerLabel(target), target.File(), onHost(session))}, nil
}

func setSingleSetting(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, key, input string, local bool) error {
	if key == settings.APPEND_SYSTEM_KEY {
		var base orchd.Optional[string]
		if !session.Host.Set {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			base = orchd.Some(cwd)
		}
		change, err := orchd.NewPromptChangeSet(orchd.PromptChangeSet{Value: input, Base: base})
		if err != nil {
			return err
		}
		listed, err := promptChange(ctx, services, session, local, change)
		if err != nil {
			return err
		}
		commands.Stdout.Print(fmt.Sprintf("%s = %s%s\n", key, listed.File.Path, onHost(session)))
		return nil
	}
	scope, err := writeScope(session, key, local)
	if err != nil {
		return err
	}
	parsed := settings.ParseSettingValue(scope.spec, input)
	if !parsed.Ok {
		return refusal.Die(fmt.Sprintf("%s: %s.", key, parsed.Reason))
	}
	if err := save(ctx, session, func() error {
		return session.Registry.WriteRegisteredSetting(scope.target, key, parsed.Value)
	}); err != nil {
		return err
	}
	commands.Stdout.Print(fmt.Sprintf("%s = %s in %s\n", key, settings.DisplaySetting(parsed.Value, scope.spec.Type), scope.where))
	return nil
}

// clearSingleSetting is `orch settings <key> --clear`: remove the key so it falls back to the next file, then the default.
func clearSingleSetting(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, key string, local bool) error {
	if key == settings.APPEND_SYSTEM_KEY {
		change, err := orchd.NewPromptChangeClear(orchd.PromptChangeClear{})
		if err != nil {
			return err
		}
		if _, err := promptChange(ctx, services, session, local, change); err != nil {
			return err
		}
		commands.Stdout.Print(fmt.Sprintf("%s cleared%s\n", key, onHost(session)))
		return nil
	}
	scope, err := writeScope(session, key, local)
	if err != nil {
		return err
	}
	if err := save(ctx, session, func() error {
		return session.Registry.ClearRegisteredSetting(scope.target, key)
	}); err != nil {
		return err
	}
	commands.Stdout.Print(fmt.Sprintf("%s cleared in %s\n", key, scope.where))
	return nil
}

func switchDefault(ctx context.Context, session *commands.SettingsSession, key, value string) error {
	if err := save(ctx, session, func() error {
		if key == "adapter" {
			checked, err := composition.ValidateSetupFlag(key, value, idStrings(orchd.AdapterIdValues))
			if err != nil {
				return err
			}
			return session.Registry.WriteRegisteredSetting(session.Global, "defaults.adapter", types.ChoiceValue(checked))
		}
		checked, err := composition.ValidateSetupFlag(key, value, idStrings(orchd.BackendIdValues))
		if err != nil {
			return err
		}
		return session.Registry.WriteRegisteredSetting(session.Global, "defaults.backend", types.ChoiceValue(checked))
	}); err != nil {
		return err
	}
	commands.Stdout.Print(fmt.Sprintf("default %s = %s\n", key, value))
	return nil
}

// settingsModels re-runs the per-harness model pickers against the installed set and records the result.
// Every harness names models in its own vocabulary, so this walks them one at a time: the
// default it launches on, then the one list that is both what it may launch and what its
// own picker cycles.
// modelTargets are the harnesses to pick models for: the one --harness names, else every enabled one.
func modelTargets(flags cli.ParsedFlags, enabled []types.AdapterId) ([]types.AdapterId, error) {
	only, given := flags.Value("--harness")
	if !given {
		return enabled, nil
	}
	checked, err := composition.ValidateSetupFlag("harness", only, idStrings(enabled))
	if err != nil {
		return nil, err
	}
	return []types.AdapterId{types.AdapterId(checked)}, nil
}

func settingsModels(ctx context.Context, services types.Services, prompter setup.Prompter, session *commands.SettingsSession, flags cli.ParsedFlags) error {
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	enabled := current.Enabled.Adapters
	if len(enabled) == 0 {
		return refusal.Die("no harnesses are installed - run: orch setup")
	}
	targets, err := modelTargets(flags, enabled)
	if err != nil {
		return err
	}
	interactive := util.IsTerminal(os.Stdout)
	model, modelGiven := flags.Value("--model")
	// With no terminal to pick on, only a named model is written; orch never picks one for the user.
	if !interactive && !modelGiven {
		return refusal.Die("orch settings models needs a terminal to pick on; without one, name the model: --model <harness>=<model>")
	}
	client := settingsDaemon(services)
	// Catalogues are stored and refreshed on a cycle, so an operator who just installed a model
	// needs a way to say "ask again now" rather than picking from yesterday's list.
	if flags.Has("--refresh") {
		commandMs := current.Timeouts.AdapterCommandMS
		if _, err := commands.AskDaemon(ctx, client, wire.CatalogueRefreshCall(wire.CatalogueRefreshParams{Host: session.Host}), &commandMs); err != nil {
			return err
		}
	}
	modelFlags := []string{}
	if modelGiven {
		modelFlags = append(modelFlags, model)
	}
	chosen, err := composition.ResolveHarnessModels(ctx, prompter, &current, commands.SetupProbes(client, session.Host).Offers, modelFlags, targets, interactive)
	if err != nil {
		return err
	}
	if chosen == nil {
		return nil
	}
	if err := save(ctx, session, func() error {
		return composition.RecordHarnessModels(ctx, session.Registry, session.Global, current, chosen.HarnessModelChoices)
	}); err != nil {
		return err
	}
	printHarnessModels(targets, *chosen)
	return nil
}

// printHarnessModels prints each harness's recorded default and model list, or why it is unchanged.
func printHarnessModels(targets []types.AdapterId, chosen composition.ModelChoicesWithOffers) {
	for _, id := range targets {
		recorded := chosen.Defaults[id]
		if recorded == "" {
			var signIn orchd.Optional[string]
			if offer, ok := chosen.Offers[string(id)]; ok {
				signIn = offer.SignIn
			}
			commands.Stdout.Print(fmt.Sprintf("  %s: unchanged - %s listed no models; %s\n", id, id, shared.SignedOutFix(string(id), signIn)))
			continue
		}
		allowed := settings.AllowlistWithDefault(chosen.Allowed[id], orchd.Some(recorded))
		listed := "(all offered)"
		if len(allowed) > 0 {
			listed = strings.Join(allowed, ", ")
		}
		commands.Stdout.Print(fmt.Sprintf("  %s: default %s, models %s\n", id, recorded, listed))
	}
}

// skillsFlags are what `orch settings skills` was asked.
type skillsFlags struct {
	storeFlag orchd.Optional[string]
	install   orchd.Optional[bool]
	link      []string
}

// linkRoots are the non-empty directories of a comma-separated --link.
func linkRoots(text string) []string {
	link := []string{}
	for _, root := range strings.Split(text, ",") {
		if root = js.Trim(root); root != "" {
			link = append(link, root)
		}
	}
	return link
}

func readSkillsFlags(invocation cli.Invocation) (skillsFlags, error) {
	flags := invocation.Flags
	storeFlag := orchd.Maybe(flags.Value("--store"))
	linkText, linkGiven := flags.Value("--link")
	var install orchd.Optional[bool]
	if flags.Has("--skills") {
		install = orchd.Some(true)
	} else if flags.Has("--no-skills") {
		install = orchd.Some(false)
	}
	var link []string
	if linkGiven {
		link = linkRoots(linkText)
	}
	if !install.Set && !storeFlag.Set && link == nil {
		return skillsFlags{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	if storeFlag.Set && js.Trim(storeFlag.Value) == "" {
		return skillsFlags{}, refusal.Die("--store needs a directory.")
	}
	if linkGiven && len(link) == 0 {
		return skillsFlags{}, refusal.Die("--link needs at least one directory.")
	}
	return skillsFlags{storeFlag: storeFlag, install: install, link: link}, nil
}

// skillRoots are where skills are stored and which harness roots link to them.
type skillRoots struct {
	store string
	link  []string
}

func writeSkillsSettings(ctx context.Context, session *commands.SettingsSession, flags skillsFlags) (bool, skillRoots, error) {
	current, err := currentSettings(session)
	if err != nil {
		return false, skillRoots{}, err
	}
	wanted := current.Skills.Install
	if flags.install.Set {
		wanted = flags.install.Value
	}
	if err := save(ctx, session, func() error {
		if err := session.Registry.WriteRegisteredSetting(session.Global, "skills.install", types.BooleanValue(wanted)); err != nil {
			return err
		}
		if flags.storeFlag.Set {
			if err := session.Registry.WriteRegisteredSetting(session.Global, "skills.store", types.TextValue(js.Trim(flags.storeFlag.Value))); err != nil {
				return err
			}
		}
		if flags.link != nil {
			return session.Registry.WriteRegisteredSetting(session.Global, "skills.link", types.MultiValue(flags.link))
		}
		return nil
	}); err != nil {
		return false, skillRoots{}, err
	}
	roots := skillRoots{store: current.Skills.Store, link: current.Skills.Link}
	if flags.storeFlag.Set {
		roots.store = js.Trim(flags.storeFlag.Value)
	}
	if flags.link != nil {
		roots.link = flags.link
	}
	return wanted, roots, nil
}

func printInstalledSkills(wanted bool, roots skillRoots, placed []string) {
	commands.Stdout.Print(fmt.Sprintf("skills.install = %t\nskills.store   = %s\nskills.link    = %s\n", wanted, roots.store, strings.Join(roots.link, ", ")))
	if wanted {
		for _, line := range placed {
			commands.Stdout.Print(fmt.Sprintf("  %s\n", line))
		}
	}
}

// settingsSkills turns skill installation on or off, and re-points the store or the harness links.
// `--skills` writes every packaged skill straight away, so the setting and what is on
// disk never disagree; `--no-skills` records the refusal and leaves whatever the user
// has there alone, since those files are theirs to remove.
func settingsSkills(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation) error {
	flags, err := readSkillsFlags(invocation)
	if err != nil {
		return err
	}
	wanted, roots, err := writeSkillsSettings(ctx, session, flags)
	if err != nil {
		return err
	}
	placed := []string{}
	if wanted {
		installed, err := commands.WriteRpc(ctx, services, wire.SkillsInstallCall(wire.SkillsInstallParams{Host: session.Host, Store: roots.store, Link: append([]string{}, roots.link...)}), types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		placed = installed.Placed
	}
	printInstalledSkills(wanted, roots, placed)
	return nil
}

// fieldNames are the names of the config fields a notifier declares.
func fieldNames(fields []orchd.NotifierField) []string {
	names := make([]string, len(fields))
	for index, field := range fields {
		names[index] = field.Name
	}
	return names
}

// rejectUndeclaredFlags exits on a flag this sink never declared, rather than silently recording nothing for it.
func rejectUndeclaredFlags(given map[string]cli.UndeclaredFlag, names []string) error {
	declared := make([]string, len(names))
	for index, name := range names {
		declared[index] = "--" + name
	}
	undeclared := []string{}
	for name := range given {
		if !slices.Contains(declared, name) {
			undeclared = append(undeclared, name)
		}
	}
	if len(undeclared) == 0 {
		return nil
	}
	sort.Strings(undeclared)
	return refusal.Die(fmt.Sprintf("Unknown flag %s. This sink takes: %s.", strings.Join(undeclared, ", "), strings.Join(append([]string{"--only"}, declared...), " ")))
}

// sinkFieldValue is the value of one sink field flag, or false when it was not given. A bare flag is no value.
func sinkFieldValue(given map[string]cli.UndeclaredFlag, name string) (string, bool) {
	held := given["--"+name].Text
	return held.Value, held.Set
}

// readNotifyStates reads `--only=<state,...>` as the states this sink fires on, or exits naming the supported set.
func readNotifyStates(flag string, given bool) ([]orchd.AgentState, error) {
	if !given {
		return nil, nil
	}
	states := []string{}
	for _, state := range strings.Split(flag, ",") {
		if state = js.Trim(state); state != "" {
			states = append(states, state)
		}
	}
	valid := []orchd.AgentState{}
	unsupported := false
	for _, state := range states {
		if orchd.AgentState(state).Valid() {
			valid = append(valid, orchd.AgentState(state))
		} else {
			unsupported = true
		}
	}
	if len(states) == 0 || unsupported {
		return nil, refusal.Die(fmt.Sprintf("--only takes a comma-separated list of: %s.", strings.Join(idStrings(orchd.AgentStateValues), ", ")))
	}
	return valid, nil
}

// recordedAnswer is the answer a recorded entry holds for one declared field, or false when it holds none.
func recordedAnswer(entry types.NotifyEntry, name string) (setup.FieldAnswer, bool) {
	switch {
	case name == "url" && entry.URL.Set:
		return setup.FieldAnswer{Line: entry.URL.Value}, true
	case name == "command" && entry.Command != nil:
		return *entry.Command, true
	}
	return setup.FieldAnswer{}, false
}

func notifyEntryTarget(entry types.NotifyEntry) string {
	if entry.Command != nil {
		if entry.Command.Argv != nil {
			return settings.DisplayTree(types.TextListValue(entry.Command.Argv).Tree)
		}
		return entry.Command.Line
	}
	if entry.URL.Set {
		return entry.URL.Value
	}
	return ""
}

func notifyEntryRow(entry types.NotifyEntry) string {
	states := settings.NOTIFY_DEFAULT_ON
	if entry.On != nil {
		states = make([]string, len(entry.On))
		for index, state := range entry.On {
			states[index] = string(state)
		}
	}
	return fmt.Sprintf("  %s  %s  %s\n", padUTF16(string(entry.ID), 8), padUTF16(strings.Join(states, ","), 26), notifyEntryTarget(entry))
}

func printNotifyEntries(session *commands.SettingsSession, asJSON bool) error {
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	configured := current.Notify
	if configured == nil {
		configured = []types.NotifyEntry{}
	}
	if asJSON {
		commands.Stdout.Print(fmt.Sprintf("%s\n", orchjson.TextIndent(configured, "")))
		return nil
	}
	commands.Stdout.Print(fmt.Sprintf("notify  %s%s\n\n", session.Global.File(), onHost(session)))
	if len(configured) == 0 {
		commands.Stdout.Print("  (none configured)\n")
		return nil
	}
	commands.Stdout.Print(fmt.Sprintf("  %s  %s  target\n", padUTF16("sink", 8), padUTF16("on", 26)))
	for _, entry := range configured {
		commands.Stdout.Print(notifyEntryRow(entry))
	}
	return nil
}

// notifierChoice is the sink named id among those the session's host offers.
func notifierChoice(ctx context.Context, services types.Services, session *commands.SettingsSession, id string) (*orchd.NotifierChoice, error) {
	client := settingsDaemon(services)
	machineMs := commands.MachineMs(client)
	probe, err := commands.AskDaemon(ctx, client, wire.NotifierProbeCall(wire.NotifierProbeParams{Host: session.Host}), &machineMs)
	if err != nil {
		return nil, err
	}
	known := make([]string, len(probe.Choices))
	for index := range probe.Choices {
		known[index] = probe.Choices[index].Id
		if probe.Choices[index].Id == id {
			return &probe.Choices[index], nil
		}
	}
	return nil, refusal.Die(fmt.Sprintf("Unknown notify sink \"%s\". Supported: %s.", id, strings.Join(known, ", ")))
}

// recordedSink is the entry already recorded for the sink id, or an empty one.
func recordedSink(entries []types.NotifyEntry, id types.NotifySinkId) types.NotifyEntry {
	for _, entry := range entries {
		if entry.ID == id {
			return entry
		}
	}
	return types.NotifyEntry{}
}

// sinkConfig is the sink's answers: each field from its flag, else as recorded, and the states from
// --only, else as recorded.
func sinkConfig(invocation cli.Invocation, recorded types.NotifyEntry, names []string) (setup.NotifierConfig, error) {
	config := setup.NotifierConfig{Fields: map[string]setup.FieldAnswer{}, On: recorded.On}
	for _, name := range names {
		if held, found := sinkFieldValue(invocation.Undeclared, name); found {
			config.Fields[name] = setup.FieldAnswer{Line: held}
		} else if answer, found := recordedAnswer(recorded, name); found {
			config.Fields[name] = answer
		}
	}
	onlyText, onlyGiven := invocation.Flags.Value("--only")
	states, err := readNotifyStates(onlyText, onlyGiven)
	if err != nil {
		return config, err
	}
	if states != nil {
		config.On = states
	}
	return config, nil
}

// missingFieldsRefusal names the flags a sink still needs.
func missingFieldsRefusal(id string, missing []string) error {
	flagsMissing := make([]string, len(missing))
	for index, field := range missing {
		flagsMissing[index] = "--" + field + "=<value>"
	}
	return refusal.Die(fmt.Sprintf("%s needs %s.", id, strings.Join(flagsMissing, " ")))
}

// withSink is a copy of entries with replacement in place of every entry for the sink id, or added.
func withSink(entries []types.NotifyEntry, id types.NotifySinkId, replacement types.NotifyEntry) []types.NotifyEntry {
	merged := append([]types.NotifyEntry{}, entries...)
	replaced := false
	for index, entry := range merged {
		if entry.ID == id {
			merged[index] = replacement
			replaced = true
		}
	}
	if !replaced {
		merged = append(merged, replacement)
	}
	return merged
}

// addNotifyEntry records one sink over whatever it already had, so a re-add changes only what the flags name.
func addNotifyEntry(ctx context.Context, services types.Services, session *commands.SettingsSession, invocation cli.Invocation) error {
	positional := invocation.Positional
	if len(positional) != 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	id := positional[0]
	choice, err := notifierChoice(ctx, services, session, id)
	if err != nil {
		return err
	}
	names := fieldNames(choice.RequiredFields)
	if err := rejectUndeclaredFlags(invocation.Undeclared, names); err != nil {
		return err
	}
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	config, err := sinkConfig(invocation, recordedSink(current.Notify, types.NotifySinkId(id)), names)
	if err != nil {
		return err
	}
	built := setup.BuildSelectedNotifyEntries([]setup.NotifierSelection{{ID: id, RequiredFields: NotifierFields(choice), Config: config}})
	written := built.Entries
	if len(built.Errors) > 0 {
		return missingFieldsRefusal(id, built.Errors[0].Missing)
	}
	if len(written) == 0 {
		return refusal.Die(id + " produced no settings entry.")
	}
	if err := WriteNotifyEntryEdit(ctx, session.Registry, session, session.Global, withSink(current.Notify, types.NotifySinkId(id), written[0]), false); err != nil {
		return err
	}
	commands.Stdout.Print(fmt.Sprintf("notify  %s%s\n\n", session.Global.File(), onHost(session)))
	for _, entry := range written {
		commands.Stdout.Print(notifyEntryRow(entry))
	}
	if !choice.Available {
		commands.Stdout.Print(fmt.Sprintf("\n  %s\n", choice.Remediation))
	}
	commands.Stdout.Print("\nverify delivery with: orch doctor\n")
	return nil
}

// WriteNotifyEntryEdit persists notifier entries for settings verbs and first-time setup.
func WriteNotifyEntryEdit(ctx context.Context, reg *settings.Registry, session *commands.SettingsSession, manager types.SettingsManager, entries []types.NotifyEntry, upsert bool) error {
	write := func() error {
		if upsert {
			return settings.WriteSettingsNotify(reg, ctx, manager, entries)
		}
		return settings.WriteNotifyEntries(reg, ctx, manager, entries)
	}
	if session == nil {
		return write()
	}
	return save(ctx, session, write)
}

// NotifierFields builds the declared configuration fields for a notifier choice.
func NotifierFields(choice *orchd.NotifierChoice) []orchd.NotifierField {
	fields := []orchd.NotifierField{}
	if choice.RequiredFields != nil {
		for _, field := range choice.RequiredFields {
			fields = append(fields, orchd.NotifierField{Name: field.Name, Label: field.Label, Description: field.Description, Secret: field.Secret})
		}
	}
	return fields
}

func removeNotifyEntry(ctx context.Context, session *commands.SettingsSession, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	id := types.NotifySinkId(invocation.Positional[0])
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	configured := current.Notify
	kept := []types.NotifyEntry{}
	ids := []types.NotifySinkId{}
	found := false
	for _, candidate := range configured {
		candidateID := candidate.ID
		ids = append(ids, candidateID)
		if candidateID == id {
			found = true
		} else {
			kept = append(kept, candidate)
		}
	}
	if !found {
		listed := "(none)"
		if len(ids) > 0 {
			listed = strings.Join(idStrings(ids), ", ")
		}
		return refusal.Die(fmt.Sprintf("No \"%s\" notify sink is configured. Configured: %s.", id, listed))
	}
	if err := WriteNotifyEntryEdit(ctx, session.Registry, session, session.Global, kept, false); err != nil {
		return err
	}
	commands.Stdout.Print(fmt.Sprintf("removed notify sink %s from %s%s\n", id, session.Global.File(), onHost(session)))
	return nil
}

// settingsNotify lists, adds, or removes the settings.json `notify` sinks the daemon delivers through.
func settingsNotify(ctx context.Context, services types.Services, session *commands.SettingsSession, invocation cli.Invocation) error {
	switch invocation.Command.Name {
	case "add":
		return addNotifyEntry(ctx, services, session, invocation)
	case "remove":
		return removeNotifyEntry(ctx, session, invocation)
	}
	if len(invocation.Positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return printNotifyEntries(session, invocation.Flags.Has("--json"))
}

// promptChange asks orchd to list or change one level's prompt entries: the global file, or with --local this project's.
func promptChange(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, local bool, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
	var project orchd.Optional[string]
	if local {
		manager, err := requiredLocalManager(session)
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		if scope, ok := projectScopeOf(manager); ok {
			directory := scope.Directory
			project = orchd.Some(directory)
		}
	}
	return commands.WriteRpc(ctx, services, wire.PromptEntriesCall(wire.PromptEntriesParams{Host: session.Host, Project: project, Change: change}), types.WriteGovernance{}, nil)
}

func printPromptEntries(listed wire.PromptEntriesResult, layer string) {
	where := ""
	if listed.Host.Set {
		where = " on " + listed.Host.Value
	}
	commands.Stdout.Print(fmt.Sprintf("prompt entries  %s%s (%s)\n\n", listed.File.Path, where, layer))
	if len(listed.Entries) == 0 {
		commands.Stdout.Print("  (none)\n")
		return
	}
	for index, entry := range listed.Entries {
		commands.Stdout.Print(fmt.Sprintf("  %d. %s\n", index+1, strings.ReplaceAll(entry, "\n", "\n     ")))
	}
}

// readEntryNumber is `remove <n>`, or a refusal: an entry number is a whole number from 1.
func readEntryNumber(invocation cli.Invocation, value string) (int, error) {
	parsed := 0.0
	if trimmed := js.Trim(value); trimmed != "" {
		number, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			integer, intErr := strconv.ParseInt(trimmed, 0, 64)
			if intErr != nil {
				number = math.NaN()
			} else {
				number = float64(integer)
			}
		}
		parsed = number
	}
	if !js.IsSafeInteger(parsed) || parsed < 1 {
		reason := fmt.Sprintf("remove needs an entry number from 1, got \"%s\"", value)
		return 0, cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	return int(parsed), nil
}

// readEntry is the words after `add` as one entry, or a refusal when they hold no text.
func readEntry(invocation cli.Invocation, words []string) (settings.PromptEntry, error) {
	entry := settings.PromptEntryFromText(strings.Join(words, " "))
	if entry == nil {
		reason := "add needs the text of an entry"
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	return *entry, nil
}

// settingsPrompt lists, adds, removes or clears the entries orch puts in the header of every task.
// promptChangeOf is the prompt change the subcommand asks for: add, remove, clear, or list.
func promptChangeOf(invocation cli.Invocation) (orchd.PromptChange, error) {
	positional := invocation.Positional
	switch invocation.Command.Name {
	case "add":
		entry, err := readEntry(invocation, positional)
		if err != nil {
			return orchd.PromptChange{}, err
		}
		return orchd.NewPromptChangeAdd(orchd.PromptChangeAdd{Entry: string(entry)})
	case "remove":
		if len(positional) != 1 {
			return orchd.PromptChange{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		position, err := readEntryNumber(invocation, positional[0])
		if err != nil {
			return orchd.PromptChange{}, err
		}
		return orchd.NewPromptChangeRemove(orchd.PromptChangeRemove{Position: int64(position)})
	case "clear":
		if len(positional) > 0 {
			return orchd.PromptChange{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		return orchd.NewPromptChangeClear(orchd.PromptChangeClear{})
	default:
		if len(positional) > 0 {
			return orchd.PromptChange{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		return orchd.NewPromptChangeList(orchd.PromptChangeList{})
	}
}

func settingsPrompt(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation) error {
	local := invocation.Flags.Has("--local")
	layer := "global"
	if local {
		layer = "local"
	}
	change, err := promptChangeOf(invocation)
	if err != nil {
		return err
	}
	listed, err := promptChange(ctx, services, session, local, change)
	if err != nil {
		return err
	}
	printPromptEntries(listed, layer)
	return nil
}

// signerRow is the grant signer's row, read from orchd; nil when orchd does not answer, and the editor
// shows every other row.
func signerRow(ctx context.Context, services types.DaemonClient, runner run.Runner) *shell.SignerRow {
	current, err := commands.CurrentSigning(ctx, services)
	if err != nil {
		return nil
	}
	shown := func(signing *orchd.SigningView) shell.SignerChoice {
		if signing == nil {
			return shell.SignerChoice(shell.Unchosen)
		}
		return shell.SignerChoice(commands.SigningKind(signing))
	}
	row := &shell.SignerRow{Shown: shown(current)}
	row.Set = func(to shell.SignerChoice) (string, error) {
		changed, err := commands.SetSigner(ctx, services, to, runner)
		if err != nil {
			return "", err
		}
		next, err := commands.CurrentSigning(ctx, services)
		if err != nil {
			return "", err
		}
		row.Shown = shown(next)
		return changed, nil
	}
	return row
}

func launchSettingsEditor(ctx context.Context, services types.Services, session *commands.SettingsSession, mode shell.SaveModeKind, runner run.Runner) (err error) {
	client := settingsDaemon(services)
	var saveMode shell.SaveMode = shell.GlobalSaveMode{}
	var project orchd.Optional[string]
	if mode == shell.SaveModeKindLocal {
		local, err := requiredLocalManager(session)
		if err != nil {
			return err
		}
		saveMode = shell.LocalSaveMode{Local: local}
		if scope, ok := projectScopeOf(local); ok {
			directory := scope.Directory
			project = orchd.Some(directory)
		}
	}
	layers := shell.SettingsLayers{
		Registry: session.Registry,
		Global:   session.Global,
		Project:  session.Local,
		Save:     session.Save,
		Prompts: func(ctx context.Context, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
			if session.Host.Set {
				// A file path on this machine means nothing on another host.
				if kind, err := change.Kind(); err == nil && kind == orchd.PromptChangeKindSet {
					set, err := change.AsSet()
					if err != nil {
						return wire.PromptEntriesResult{}, err
					}
					set.Base = orchd.Optional[string]{}
					change, err = orchd.NewPromptChangeSet(set)
					if err != nil {
						return wire.PromptEntriesResult{}, err
					}
				}
			}
			return commands.CallDaemon(ctx, client, wire.PromptEntriesCall(wire.PromptEntriesParams{Host: session.Host, Project: project, Change: change}), types.WriteGovernance{}, nil)
		},
	}
	if !session.Host.Set {
		layers.Signer = signerRow(ctx, client, runner)
	}
	terminal, restore, err := tui.OpenTerminal()
	if err != nil {
		return refusal.Die(err.Error())
	}
	defer func() { err = errors.Join(err, restore()) }()
	if err := shell.RunSettingsEditor(ctx, layers, saveMode, commands.SetupProbes(client, session.Host).Offers, terminal); err != nil {
		return refusal.Die(err.Error())
	}
	return nil
}

func switchSettingsDefaults(ctx context.Context, session *commands.SettingsSession, harness, plexer orchd.Optional[string]) (bool, error) {
	if harness.Set {
		if err := switchDefault(ctx, session, "adapter", harness.Value); err != nil {
			return false, err
		}
	}
	if plexer.Set {
		if err := switchDefault(ctx, session, "backend", plexer.Value); err != nil {
			return false, err
		}
	}
	return harness.Set || plexer.Set, nil
}

// provenanceRow is one settings row and where its value comes from.
type provenanceRow struct {
	Key     string
	Value   types.SettingValue
	Source  types.SettingSource
	Display string
	// AgentWritable is whether `agents.writable_settings` lets an agent write this key.
	AgentWritable bool
}

func projectHasValue(values map[string]json.RawMessage, path []string) bool {
	if len(path) == 0 {
		return false
	}
	value, found := values[path[0]]
	for _, key := range path[1:] {
		if !found {
			return false
		}
		var object map[string]json.RawMessage
		if err := json.Unmarshal(value, &object); err != nil {
			return false
		}
		value, found = object[key]
	}
	return found
}

func collectSettingsProvenance(session *commands.SettingsSession, current types.OrchSettings, project types.ProjectSettings) ([]provenanceRow, error) {
	// One model row per installed harness: each names models in its own vocabulary,
	// so there is no single "the model" to report.
	modelRows := make([]provenanceRow, 0, len(current.Enabled.Adapters))
	for _, harness := range current.Enabled.Adapters {
		model := "(none)"
		source := types.SettingSourceDefault
		if installed, ok := current.Defaults.Models[harness]; ok {
			model = installed
			source = types.SettingSourceGlobal
		}
		modelRows = append(modelRows, provenanceRow{Key: fmt.Sprintf("model (%s)", harness), Value: types.TextValue(model), Source: source, Display: model})
	}

	provenance := []provenanceRow{}
	// Every declared setting, in the registry's own declaration order. The registry
	// is the single source of truth for a setting, and
	// that includes whether the CLI shows it at all and what it is called. A setting
	// nobody can print is a setting nobody can find.
	for _, spec := range session.Registry.Specs() {
		value, err := spec.Read(current)
		if err != nil {
			return nil, err
		}
		path := strings.Split(spec.Key, ".")
		installed, err := hasRawSetting(session.Global, path...)
		if err != nil {
			return nil, err
		}
		inProject := false
		if project.Values != nil {
			inProject = projectHasValue(project.Values, path)
		}
		source := types.SettingSourceDefault
		if inProject {
			source = types.SettingSourceProject
		} else if installed {
			source = types.SettingSourceGlobal
		}
		display := settings.DisplaySetting(value, spec.Type)
		provenance = append(provenance, provenanceRow{Key: spec.Key, Value: value, Source: source, Display: display, AgentWritable: policy.AgentMayWriteSetting(agentInput(current), spec.Key)})
	}
	return append(provenance, modelRows...), nil
}

// agentColumn is the last table column: who may write the row. Blank is the human alone.
const agentColumn = "agent"

func printSettingsJSON(current types.OrchSettings, provenance []provenanceRow, project types.ProjectSettings) {
	enabledSet := len(current.Enabled.Adapters) > 0 || len(current.Enabled.Backends) > 0
	out := orchjson.OrderedObject[orchd.SettingProvenance]{}
	positions := map[string]int{}
	put := func(key string, entry orchd.SettingProvenance) {
		if position, present := positions[key]; present {
			out[position].Value = entry
			return
		}
		positions[key] = len(out)
		out = append(out, orchjson.OrderedField[orchd.SettingProvenance]{Key: key, Value: entry})
	}
	for _, row := range provenance {
		put(row.Key, orchd.SettingProvenance{Value: row.Value, Source: orchd.SettingProvenanceSource(row.Source), AgentWritable: row.AgentWritable})
	}
	enabledSource := orchd.SettingProvenanceSource("default")
	if enabledSet {
		enabledSource = "global"
	}
	put("enabled", orchd.SettingProvenance{Value: current.Enabled, Source: enabledSource})
	put("project_file", orchd.SettingProvenance{Value: project.File, Source: orchd.SettingProvenanceSource(project.State.Kind)})
	if string(project.State.Kind) == "invalid" {
		put("project_error", orchd.SettingProvenance{Value: project.State.Message, Source: "invalid"})
	}
	commands.Stdout.Print(orchjson.Text(out, true) + "\n")
}

// printSettingsFiles prints the files the table reads: the global one, then the local one over it, and the local one's error.
func printSettingsFiles(session *commands.SettingsSession, project types.ProjectSettings) {
	commands.Stdout.Print(fmt.Sprintf("%s  %s%s\n", settings.SourceLabels[types.SettingSourceGlobal], session.Global.File(), onHost(session)))
	if project.File.Set {
		none := ""
		if string(project.State.Kind) == "none" {
			none = " (none yet)"
		}
		commands.Stdout.Print(fmt.Sprintf("%s   %s%s\n", settings.SourceLabels[types.SettingSourceProject], project.File.Value, none))
	}
	if string(project.State.Kind) == "invalid" && project.State.Message.Set {
		commands.Stdout.Print(fmt.Sprintf("\n  %s\n  The global settings apply until it is fixed, and a write to it is refused.\n", project.State.Message.Value))
	}
}

// printSettingsRows prints the settings table: the files, then each row with its value and source.
func printSettingsRows(session *commands.SettingsSession, provenance []provenanceRow, project types.ProjectSettings) {
	width, valueWidth, sourceWidth := 0, 0, 0
	for _, row := range provenance {
		width = max(width, unitsOf(row.Key))
		valueWidth = max(valueWidth, unitsOf(row.Display))
		sourceWidth = max(sourceWidth, unitsOf(settings.SourceLabels[row.Source]))
	}
	printSettingsFiles(session, project)
	commands.Stdout.Print("\n")
	for _, row := range provenance {
		writable := ""
		if row.AgentWritable {
			writable = agentColumn
		}
		commands.Stdout.Print(fmt.Sprintf("  %s  %s  %s  %s\n", padUTF16(row.Key, width), padUTF16(row.Display, valueWidth), padUTF16(settings.SourceLabels[row.Source], sourceWidth), writable))
	}
	commands.Stdout.Print(fmt.Sprintf("\n  %s: an agent may write that row. Change it: orch settings allow|disallow <key>\n", agentColumn))
}

// printInstallSummary prints the global summary under the table: what is enabled, each harness's model lists, and the counts.
func printInstallSummary(current types.OrchSettings) {
	commands.Stdout.Print("\n")
	adapters, backends := "(none)", "(none)"
	if len(current.Enabled.Adapters) > 0 {
		adapters = strings.Join(idStrings(current.Enabled.Adapters), ", ")
	}
	if len(current.Enabled.Backends) > 0 {
		backends = strings.Join(idStrings(current.Enabled.Backends), ", ")
	}
	commands.Stdout.Print(fmt.Sprintf("  enabled.adapters  %s\n", adapters))
	commands.Stdout.Print(fmt.Sprintf("  enabled.backends  %s\n", backends))
	for _, harness := range current.Enabled.Adapters {
		// Two lists, never conflated: the quicklist that harness's own picker shows, then the
		// gate its spawns are held to. A model missing from the first is still launchable.
		commands.Stdout.Print(modelListRow("picker", string(harness), current.Models.Preferred[harness], "(none)"))
		commands.Stdout.Print(modelListRow("allowed", string(harness), settings.AllowedModelPatterns(current, harness), "(all offered)"))
	}
	commands.Stdout.Print(fmt.Sprintf("  hosts               %d\n", len(current.Hosts)))
	commands.Stdout.Print(fmt.Sprintf("  spaces              %d\n", len(current.Spaces)))
	commands.Stdout.Print(fmt.Sprintf("  notify              %d\n", len(current.Notify)))
}

// settingsKeyVerb clears one key with --clear, or sets one key to a value.
func settingsKeyVerb(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation, local bool) error {
	positional := invocation.Positional
	if invocation.Flags.Has("--clear") {
		if len(positional) != 1 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		return clearSingleSetting(ctx, services, session, positional[0], local)
	}
	if len(positional) == 2 {
		return setSingleSetting(ctx, services, session, positional[0], positional[1], local)
	}
	return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
}

// settingsRoot prints each resolvable setting with its winning source, sets one, or switches the active default via --harness/--plexer.
func settingsRoot(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	local := flags.Has("--local")
	if flags.Has("--clear") || len(positional) > 0 {
		return settingsKeyVerb(ctx, services, session, invocation, local)
	}
	project, err := projectFileOf(session)
	if err != nil {
		return refusal.Die(err.Error())
	}
	current := project.Settings
	harness := orchd.Maybe(flags.Value("--harness"))
	plexer := orchd.Maybe(flags.Value("--plexer"))
	switched, err := switchSettingsDefaults(ctx, session, harness, plexer)
	if err != nil || switched {
		return err
	}
	collected, err := collectSettingsProvenance(session, current, project)
	if err != nil {
		return err
	}
	provenance := []provenanceRow{}
	for _, row := range collected {
		if !local || row.Source == types.SettingSourceProject {
			provenance = append(provenance, row)
		}
	}
	if flags.Has("--json") {
		printSettingsJSON(current, provenance, project)
		return nil
	}
	printSettingsRows(session, provenance, project)
	if !local {
		printInstallSummary(current)
	}
	return nil
}

// wantsLocal reports whether the invocation acts on this directory's project file.
func wantsLocal(invocation cli.Invocation, editing bool, mode shell.SaveModeKind) bool {
	return invocation.Flags.Has("--local") || (editing && mode == shell.SaveModeKindLocal)
}

// CmdSettings is `orch settings` and every subcommand under it, then each harness file the settings build is brought in step.
func CmdSettings(ctx context.Context, reg *settings.Registry, services types.Services, args []string, runner run.Runner, prompter setup.Prompter) error {
	mode, editing := settingsEditorMode(args, util.IsTerminal(os.Stdin))
	invocation, err := commands.ParseCommand("settings", args)
	if err != nil {
		return err
	}
	host := orchd.Maybe(invocation.Flags.Value("--host"))
	if host.Set && wantsLocal(invocation, editing, mode) {
		return refusal.Die("--local acts on this directory's project file, on this machine. Drop --local: orch settings --host reads and writes that host's global file.")
	}
	var directory *string
	if !host.Set {
		directory = commands.ProjectDirectoryOf(services.Settings)
	}
	client := settingsDaemon(services)
	opened, err := commands.OpenSettingsSession(ctx, reg, client, host, directory)
	if err != nil {
		return refusal.Die(err.Error())
	}
	session := &opened
	if editing {
		return launchSettingsEditor(ctx, services, session, mode, runner)
	}
	return runSettingsVerb(ctx, services, client, prompter, session, invocation)
}

// runSettingsVerb runs the settings subcommand the invocation names, or the root verb.
func runSettingsVerb(ctx context.Context, services types.Services, client types.DaemonClient, prompter setup.Prompter, session *commands.SettingsSession, invocation cli.Invocation) error {
	subcommand := ""
	if len(invocation.Path) > 1 {
		subcommand = invocation.Path[1]
	}
	switch subcommand {
	case "models":
		return settingsModels(ctx, services, prompter, session, invocation.Flags)
	case "thinking":
		return settingsThinking(ctx, session, invocation)
	case "skills":
		return settingsSkills(ctx, client, session, invocation)
	case "notify":
		return settingsNotify(ctx, services, session, invocation)
	case "prompt":
		return settingsPrompt(ctx, client, session, invocation)
	case "allow":
		return settingsAgentWritable(ctx, session, invocation, policy.AllowAgentSetting)
	case "disallow":
		return settingsAgentWritable(ctx, session, invocation, policy.DisallowAgentSetting)
	}
	return settingsRoot(ctx, client, session, invocation)
}

// settingsThinking sets the thinking effort a launch uses when nothing overrides it.
//
// Thinking is its own axis, configurable through orch rather
// than by hand-editing settings.json, and it applies to any model and any harness.
// A bare level sets the global default; `--harness <harness>` sets that harness's override,
// and `--clear` with `--harness` removes it.
func settingsThinking(ctx context.Context, session *commands.SettingsSession, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	harness, err := thinkingHarness(orchd.Maybe(flags.Value("--harness")))
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	if flags.Has("--clear") {
		return clearThinkingOverride(ctx, session, harness)
	}
	if len(positional) == 0 {
		return printThinking(session)
	}
	level := positional[0]
	if !policy.IsThinkingLevel(level) {
		return fmt.Errorf("unknown thinking level %s; valid levels: %s", quoted(level), strings.Join(idStrings(orchd.ThinkingLevelValues), ", "))
	}
	return setThinking(ctx, session, harness, types.ThinkingLevel(level))
}

// thinkingHarness is the harness a thinking setting names with --harness, refused unless orch knows it.
func thinkingHarness(flag orchd.Optional[string]) (*types.AdapterId, error) {
	if !flag.Set {
		return nil, nil
	}
	if shared.IsAdapterId(flag.Value) {
		harness := types.AdapterId(flag.Value)
		return &harness, nil
	}
	return nil, fmt.Errorf("unknown harness %s; known harnesses: %s", quoted(flag.Value), strings.Join(idStrings(orchd.AdapterIdValues), ", "))
}

// clearThinkingOverride removes one harness's thinking override: the global default always has a value.
func clearThinkingOverride(ctx context.Context, session *commands.SettingsSession, harness *types.AdapterId) error {
	if harness == nil {
		return errors.New("--clear needs --harness <harness>: the global default always has a value")
	}
	byHarness, err := thinkingByHarness(session)
	if err != nil {
		return err
	}
	delete(byHarness, *harness)
	return writeThinking(ctx, session, "defaults.thinking_by_harness", thinkingOverrides(byHarness), fmt.Sprintf("cleared the thinking override for %s\n", *harness))
}

// defaultThinking is the thinking level the settings default to.
func defaultThinking(reg *settings.Registry) string {
	encoded, err := json.Marshal(reg.Defaults())
	if err != nil {
		return ""
	}
	var tree struct {
		Defaults struct {
			Thinking string `json:"thinking"`
		} `json:"defaults"`
	}
	if json.Unmarshal(encoded, &tree) != nil {
		return ""
	}
	return tree.Defaults.Thinking
}

// printThinking prints the global thinking default and each harness's override.
func printThinking(session *commands.SettingsSession) error {
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	level := string(current.Defaults.Thinking)
	if level == "" {
		level = defaultThinking(session.Registry)
	}
	commands.Stdout.Print(fmt.Sprintf("thinking  %s\n", level))
	for _, harness := range slices.Sorted(maps.Keys(current.Defaults.ThinkingByHarness)) {
		commands.Stdout.Print(fmt.Sprintf("thinking (%s)  %s\n", harness, current.Defaults.ThinkingByHarness[harness]))
	}
	return nil
}

// setThinking sets the global thinking default, or with a harness, that harness's override.
func setThinking(ctx context.Context, session *commands.SettingsSession, harness *types.AdapterId, level types.ThinkingLevel) error {
	if harness == nil {
		return writeThinking(ctx, session, "defaults.thinking", types.ChoiceValue(level), fmt.Sprintf("thinking  %s\n", level))
	}
	byHarness, err := thinkingByHarness(session)
	if err != nil {
		return err
	}
	byHarness[*harness] = level
	return writeThinking(ctx, session, "defaults.thinking_by_harness", thinkingOverrides(byHarness), fmt.Sprintf("thinking (%s)  %s\n", *harness, level))
}

func thinkingByHarness(session *commands.SettingsSession) (map[types.AdapterId]types.ThinkingLevel, error) {
	current, err := currentSettings(session)
	if err != nil {
		return nil, err
	}
	byHarness := make(map[types.AdapterId]types.ThinkingLevel)
	for key, value := range current.Defaults.ThinkingByHarness {
		byHarness[key] = value
	}
	return byHarness, nil
}

// thinkingOverrides is the per-harness thinking levels as a setting value, in alphabetical order.
func thinkingOverrides(byHarness map[types.AdapterId]types.ThinkingLevel) types.ListValue {
	tree := &schema.Value{Kind: schema.Object}
	for _, harness := range slices.Sorted(maps.Keys(byHarness)) {
		tree.Set(string(harness), &schema.Value{Kind: schema.String, Str: string(byHarness[harness])})
	}
	return types.ListValue{Tree: tree}
}

func writeThinking(ctx context.Context, session *commands.SettingsSession, key string, value types.SettingValue, output string) error {
	if err := save(ctx, session, func() error {
		return session.Registry.WriteRegisteredSetting(session.Global, key, value)
	}); err != nil {
		return err
	}
	commands.Stdout.Print(output)
	return nil
}
