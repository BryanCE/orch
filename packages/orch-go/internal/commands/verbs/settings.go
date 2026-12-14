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

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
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
		return types.OrchSettings{}, refusal.Die(util.ErrorMessage(err))
	}
	return current, nil
}

// hasRawSetting says whether settings.json itself holds a nested setting, so normalized defaults do not claim its provenance.
func hasRawSetting(global types.SettingsManager, keys ...string) bool {
	text := global.Text()
	if text == nil {
		return false
	}
	level := json.RawMessage(*text)
	for _, key := range keys {
		var record map[string]json.RawMessage
		// Absent or invalid: loadSettings already surfaced any real error before this ran.
		if json.Unmarshal(level, &record) != nil {
			return false
		}
		next, present := record[key]
		if !present {
			return false
		}
		level = next
	}
	return true
}

// save runs one write against the session's files and has orchd write them, or exits with the refusal.
func save(ctx context.Context, session *commands.SettingsSession, write func() error) error {
	if err := session.Save(ctx, write); err != nil {
		return refusal.Die(util.ErrorMessage(err))
	}
	return nil
}

// onHost says where a write landed, for its message: the host, when it is not this machine.
func onHost(session *commands.SettingsSession) string {
	if session.Host == nil {
		return ""
	}
	return " on " + *session.Host
}

// modelListRow is one harness's model list as a settings row: its count and specs, or what empty means for it.
func modelListRow(label, harness string, models []string, empty string) string {
	shown := empty
	if len(models) > 0 {
		shown = fmt.Sprintf("%d: %s", len(models), strings.Join(models, ", "))
	}
	return fmt.Sprintf("  %s%s\n", padUTF16(label+" ("+harness+")", 20), shown)
}

func nearestSettingKeys(key string) string {
	keys := make([]string, len(settings.SETTINGS_REGISTRY))
	for index, setting := range settings.SETTINGS_REGISTRY {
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

// SettingsEditorMode is the editor a call opens on a TTY: editing the global file for a bare call, the
// local file for a bare `--local`. False takes the print path, as every other flag and a pipe do.
func SettingsEditorMode(args []string, isTTY bool) (shell.SaveModeKind, bool) {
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
func writableSpec(key string) (types.SettingSpec, error) {
	for _, setting := range settings.SETTINGS_REGISTRY {
		if setting.Key != key {
			continue
		}
		if setting.Write == nil {
			return types.SettingSpec{}, refusal.Die(key + " is read-only; edit it with orch setup.")
		}
		return setting, nil
	}
	return types.SettingSpec{}, refusal.Die(fmt.Sprintf("Unknown setting %s. Nearest valid keys: %s.", quoted(key), nearestSettingKeys(key)))
}

// projectScopeOf is the project scope a manager writes, when it writes a project's file.
func projectScopeOf(manager types.SettingsManager) (types.ProjectSettingsScope, bool) {
	switch scope := manager.Scope().(type) {
	case types.ProjectSettingsScope:
		return scope, true
	case *types.ProjectSettingsScope:
		return *scope, true
	}
	return types.ProjectSettingsScope{}, false
}

// projectFileOf is the project file this command shows: its project's, or none for the global file alone.
func projectFileOf(session *commands.SettingsSession) (types.ProjectSettings, error) {
	if session.Local != nil {
		if scope, ok := projectScopeOf(session.Local); ok {
			return settings.ManagedProjectSettings(session.Local, scope)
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
	if spec.Scope == "global" {
		return nil, refusal.Die(spec.Key + " is global only: it spans every project, so a project file cannot hold it. Drop --local.")
	}
	return requiredLocalManager(session)
}

// allowTarget is the one key allow or disallow names: registered, writable, and not the allow list itself.
func allowTarget(invocation cli.Invocation) (string, error) {
	if len(invocation.Positional) != 1 {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	key := invocation.Positional[0]
	if _, err := writableSpec(key); err != nil {
		return "", err
	}
	if refused := policy.GuardSettingRefusal(key); refused != nil {
		return "", refusal.Die(*refused)
	}
	return key, nil
}

func agentInput(current types.OrchSettings) policy.AgentSettingsInput {
	return policy.AgentSettingsInput{Agents: policy.AgentSettings{WritableSettings: current.Agents.WritableSettings}}
}

func writeAgentWritable(ctx context.Context, session *commands.SettingsSession, keys []string) error {
	if err := save(ctx, session, func() error {
		return settings.WriteRegisteredSetting(session.Global, policy.WritableSettingsKey, types.TextListValue(keys))
	}); err != nil {
		return err
	}
	listed := "(none)"
	if len(keys) > 0 {
		listed = strings.Join(keys, ", ")
	}
	_, _ = fmt.Fprintf(commands.Stdout, "agents may write: %s\n", listed)
	return nil
}

// settingsAllow is `orch settings allow <key>`: let an agent write that setting.
func settingsAllow(ctx context.Context, session *commands.SettingsSession, invocation cli.Invocation) error {
	key, err := allowTarget(invocation)
	if err != nil {
		return err
	}
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	return writeAgentWritable(ctx, session, policy.AllowAgentSetting(agentInput(current), key))
}

// settingsDisallow is `orch settings disallow <key>`: the human alone writes that setting again.
func settingsDisallow(ctx context.Context, session *commands.SettingsSession, invocation cli.Invocation) error {
	key, err := allowTarget(invocation)
	if err != nil {
		return err
	}
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	return writeAgentWritable(ctx, session, policy.DisallowAgentSetting(agentInput(current), key))
}

// writeScopeOf is the writable key a set or a clear names, and the file it lands in, labelled.
type writeScopeOf struct {
	spec   types.SettingSpec
	target types.SettingsManager
	where  string
}

// writeScope finds the writable key a set or a clear names, and the file it lands in, labelled. orchd rules on who may write it.
func writeScope(session *commands.SettingsSession, key string, local bool) (writeScopeOf, error) {
	spec, err := writableSpec(key)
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
		var base *string
		if session.Host == nil {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			base = &cwd
		}
		change, err := orchd.NewPromptChangeSet(orchd.PromptChangeSet{Value: input, Base: base})
		if err != nil {
			return err
		}
		listed, err := promptChange(ctx, services, session, local, change)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(commands.Stdout, "%s = %s%s\n", key, listed.File.Path, onHost(session))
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
		return settings.WriteRegisteredSetting(scope.target, key, parsed.Value)
	}); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(commands.Stdout, "%s = %s in %s\n", key, settings.DisplaySetting(parsed.Value, scope.spec.Type), scope.where)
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
		_, _ = fmt.Fprintf(commands.Stdout, "%s cleared%s\n", key, onHost(session))
		return nil
	}
	scope, err := writeScope(session, key, local)
	if err != nil {
		return err
	}
	if err := save(ctx, session, func() error {
		return settings.ClearRegisteredSetting(scope.target, key)
	}); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(commands.Stdout, "%s cleared in %s\n", key, scope.where)
	return nil
}

func switchDefault(ctx context.Context, session *commands.SettingsSession, key, value string) error {
	if err := save(ctx, session, func() error {
		if key == "adapter" {
			checked, err := composition.ValidateSetupFlag(key, value, idStrings(types.ADAPTER_IDS[:]))
			if err != nil {
				return err
			}
			return settings.WriteRegisteredSetting(session.Global, "defaults.adapter", types.ChoiceValue(checked))
		}
		checked, err := composition.ValidateSetupFlag(key, value, idStrings(types.BACKEND_IDS[:]))
		if err != nil {
			return err
		}
		return settings.WriteRegisteredSetting(session.Global, "defaults.backend", types.ChoiceValue(checked))
	}); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(commands.Stdout, "default %s = %s\n", key, value)
	return nil
}

// settingsModels re-runs the per-harness model pickers against the installed set and records the result.
// Every harness names models in its own vocabulary, so this walks them one at a time: the
// default it launches on, then the one list that is both what it may launch and what its
// own picker cycles.
func settingsModels(ctx context.Context, services types.Services, prompter setup.Prompter, session *commands.SettingsSession, flags cli.ParsedFlags) error {
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	enabled := current.Enabled.Adapters
	if len(enabled) == 0 {
		return refusal.Die("no harnesses are installed - run: orch setup")
	}
	targets := enabled
	if only := flags.Value("--harness"); only != nil {
		checked, err := composition.ValidateSetupFlag("harness", *only, idStrings(enabled))
		if err != nil {
			return err
		}
		targets = []types.AdapterId{types.AdapterId(checked)}
	}
	interactive := util.IsTerminal(os.Stdout)
	model := flags.Value("--model")
	// With no terminal to pick on, only a named model is written; orch never picks one for the user.
	if !interactive && model == nil {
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
	if model != nil {
		modelFlags = append(modelFlags, *model)
	}
	chosen, err := composition.ResolveHarnessModels(ctx, prompter, &current, commands.SetupProbes(client, session.Host).Offers, modelFlags, targets, interactive)
	if err != nil {
		return err
	}
	if chosen == nil {
		return nil
	}
	if err := save(ctx, session, func() error {
		return composition.RecordHarnessModels(ctx, session.Global, current, chosen.HarnessModelChoices)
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
			var signIn *string
			if offer, ok := chosen.Offers[string(id)]; ok {
				signIn = offer.SignIn
			}
			_, _ = fmt.Fprintf(commands.Stdout, "  %s: unchanged - %s listed no models; %s\n", id, id, shared.SignedOutFix(string(id), signIn))
			continue
		}
		allowed := settings.AllowlistWithDefault(chosen.Allowed[id], &recorded)
		listed := "(all offered)"
		if len(allowed) > 0 {
			listed = strings.Join(allowed, ", ")
		}
		_, _ = fmt.Fprintf(commands.Stdout, "  %s: default %s, models %s\n", id, recorded, listed)
	}
}

// skillsFlags are what `orch settings skills` was asked.
type skillsFlags struct {
	storeFlag *string
	install   *bool
	link      []string
}

func readSkillsFlags(invocation cli.Invocation) (skillsFlags, error) {
	flags := invocation.Flags
	storeFlag := flags.Value("--store")
	linkFlag := flags.Value("--link")
	var install *bool
	if flags.Has("--skills") {
		wanted := true
		install = &wanted
	} else if flags.Has("--no-skills") {
		wanted := false
		install = &wanted
	}
	var link []string
	if linkFlag != nil {
		link = []string{}
		for _, root := range strings.Split(*linkFlag, ",") {
			if root = js.Trim(root); root != "" {
				link = append(link, root)
			}
		}
	}
	if install == nil && storeFlag == nil && link == nil {
		return skillsFlags{}, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	if storeFlag != nil && js.Trim(*storeFlag) == "" {
		return skillsFlags{}, refusal.Die("--store needs a directory.")
	}
	if linkFlag != nil && len(link) == 0 {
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
	if flags.install != nil {
		wanted = *flags.install
	}
	if err := save(ctx, session, func() error {
		if err := settings.WriteRegisteredSetting(session.Global, "skills.install", types.BooleanValue(wanted)); err != nil {
			return err
		}
		if flags.storeFlag != nil {
			if err := settings.WriteRegisteredSetting(session.Global, "skills.store", types.TextValue(js.Trim(*flags.storeFlag))); err != nil {
				return err
			}
		}
		if flags.link != nil {
			return settings.WriteRegisteredSetting(session.Global, "skills.link", types.MultiValue(flags.link))
		}
		return nil
	}); err != nil {
		return false, skillRoots{}, err
	}
	roots := skillRoots{store: current.Skills.Store, link: current.Skills.Link}
	if flags.storeFlag != nil {
		roots.store = js.Trim(*flags.storeFlag)
	}
	if flags.link != nil {
		roots.link = flags.link
	}
	return wanted, roots, nil
}

func printInstalledSkills(wanted bool, roots skillRoots, placed []string) {
	_, _ = fmt.Fprintf(commands.Stdout, "skills.install = %t\nskills.store   = %s\nskills.link    = %s\n", wanted, roots.store, strings.Join(roots.link, ", "))
	if wanted {
		for _, line := range placed {
			_, _ = fmt.Fprintf(commands.Stdout, "  %s\n", line)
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
func fieldNames(fields any) []string {
	encoded, err := json.Marshal(fields)
	if err != nil {
		return nil
	}
	var declared []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(encoded, &declared) != nil {
		return nil
	}
	names := make([]string, len(declared))
	for index, field := range declared {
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
	if held == nil {
		return "", false
	}
	return *held, true
}

// readNotifyStates reads `--only=<state,...>` as the states this sink fires on, or exits naming the supported set.
func readNotifyStates(flag *string) ([]orchd.AgentState, error) {
	if flag == nil {
		return nil, nil
	}
	states := []string{}
	for _, state := range strings.Split(*flag, ",") {
		if state = js.Trim(state); state != "" {
			states = append(states, state)
		}
	}
	valid := []orchd.AgentState{}
	unsupported := false
	for _, state := range states {
		if agentstate.IsAgentState(orchd.AgentState(state)) {
			valid = append(valid, orchd.AgentState(state))
		} else {
			unsupported = true
		}
	}
	if len(states) == 0 || unsupported {
		return nil, refusal.Die(fmt.Sprintf("--only takes a comma-separated list of: %s.", strings.Join(idStrings(agentstate.AgentStates), ", ")))
	}
	return valid, nil
}

// recordedAnswer is the answer a recorded entry holds for one declared field, or false when it holds none.
func recordedAnswer(entry types.NotifyEntry, name string) (setup.FieldAnswer, bool) {
	switch {
	case name == "url" && entry.URL != nil:
		return setup.FieldAnswer{Line: *entry.URL}, true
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
	if entry.URL != nil {
		return *entry.URL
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
	return fmt.Sprintf("  %s  %s  %s\n", padUTF16(entry.ID, 8), padUTF16(strings.Join(states, ","), 26), notifyEntryTarget(entry))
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
		_, _ = fmt.Fprintf(commands.Stdout, "%s\n", orchjson.TextIndent(configured, ""))
		return nil
	}
	_, _ = fmt.Fprintf(commands.Stdout, "notify  %s%s\n\n", session.Global.File(), onHost(session))
	if len(configured) == 0 {
		_, _ = fmt.Fprint(commands.Stdout, "  (none configured)\n")
		return nil
	}
	_, _ = fmt.Fprintf(commands.Stdout, "  %s  %s  target\n", padUTF16("sink", 8), padUTF16("on", 26))
	for _, entry := range configured {
		_, _ = fmt.Fprint(commands.Stdout, notifyEntryRow(entry))
	}
	return nil
}

// addNotifyEntry records one sink over whatever it already had, so a re-add changes only what the flags name.
func addNotifyEntry(ctx context.Context, services types.Services, session *commands.SettingsSession, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) != 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	id := positional[0]
	client := settingsDaemon(services)
	machineMs := commands.MachineMs(client)
	probe, err := commands.AskDaemon(ctx, client, wire.NotifierProbeCall(wire.NotifierProbeParams{Host: session.Host}), &machineMs)
	if err != nil {
		return err
	}
	var choice *orchd.NotifierChoice
	known := make([]string, len(probe.Choices))
	for index := range probe.Choices {
		known[index] = probe.Choices[index].Id
		if probe.Choices[index].Id == id {
			choice = &probe.Choices[index]
		}
	}
	if choice == nil {
		return refusal.Die(fmt.Sprintf("Unknown notify sink \"%s\". Supported: %s.", id, strings.Join(known, ", ")))
	}
	names := fieldNames(choice.RequiredFields)
	if err := rejectUndeclaredFlags(invocation.Undeclared, names); err != nil {
		return err
	}

	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	var recorded types.NotifyEntry
	for _, entry := range current.Notify {
		if entry.ID == id {
			recorded = entry
			break
		}
	}
	config := setup.NotifierConfig{Fields: map[string]setup.FieldAnswer{}, On: recorded.On}
	for _, name := range names {
		if held, found := sinkFieldValue(invocation.Undeclared, name); found {
			config.Fields[name] = setup.FieldAnswer{Line: held}
		} else if answer, found := recordedAnswer(recorded, name); found {
			config.Fields[name] = answer
		}
	}
	states, err := readNotifyStates(flags.Value("--only"))
	if err != nil {
		return err
	}
	if states != nil {
		config.On = states
	}

	requiredFields := NotifierFields(choice)
	built := setup.BuildSelectedNotifyEntries([]setup.NotifierSelection{{ID: id, RequiredFields: requiredFields, Config: config}})
	written := built.Entries
	if len(built.Errors) > 0 {
		missing := built.Errors[0].Missing
		flagsMissing := make([]string, len(missing))
		for index, field := range missing {
			flagsMissing[index] = "--" + field + "=<value>"
		}
		return refusal.Die(fmt.Sprintf("%s needs %s.", id, strings.Join(flagsMissing, " ")))
	}

	if len(written) == 0 {
		return refusal.Die(id + " produced no settings entry.")
	}
	replacement := written[0]
	merged := append([]types.NotifyEntry{}, current.Notify...)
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
	if err := WriteNotifyEntryEdit(ctx, session, session.Global, merged, false); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(commands.Stdout, "notify  %s%s\n\n", session.Global.File(), onHost(session))
	for _, entry := range written {
		_, _ = fmt.Fprint(commands.Stdout, notifyEntryRow(entry))
	}
	if !choice.Available {
		_, _ = fmt.Fprintf(commands.Stdout, "\n  %s\n", choice.Remediation)
	}
	_, _ = fmt.Fprint(commands.Stdout, "\nverify delivery with: orch doctor\n")
	return nil
}

// WriteNotifyEntryEdit persists notifier entries for settings verbs and first-time setup.
func WriteNotifyEntryEdit(ctx context.Context, session *commands.SettingsSession, manager types.SettingsManager, entries []types.NotifyEntry, upsert bool) error {
	write := func() error {
		if upsert {
			return settings.WriteSettingsNotify(ctx, manager, entries)
		}
		return settings.WriteNotifyEntries(ctx, manager, entries)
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
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	id := invocation.Positional[0]
	current, err := currentSettings(session)
	if err != nil {
		return err
	}
	configured := current.Notify
	kept := []types.NotifyEntry{}
	ids := []string{}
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
			listed = strings.Join(ids, ", ")
		}
		return refusal.Die(fmt.Sprintf("No \"%s\" notify sink is configured. Configured: %s.", id, listed))
	}
	if err := WriteNotifyEntryEdit(ctx, session, session.Global, kept, false); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(commands.Stdout, "removed notify sink %s from %s%s\n", id, session.Global.File(), onHost(session))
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
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return printNotifyEntries(session, invocation.Flags.Has("--json"))
}

// promptChange asks orchd to list or change one level's prompt entries: the global file, or with --local this project's.
func promptChange(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, local bool, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
	var project *string
	if local {
		manager, err := requiredLocalManager(session)
		if err != nil {
			return wire.PromptEntriesResult{}, err
		}
		if scope, ok := projectScopeOf(manager); ok {
			directory := scope.Directory
			project = &directory
		}
	}
	return commands.WriteRpc(ctx, services, wire.PromptEntriesCall(wire.PromptEntriesParams{Host: session.Host, Project: project, Change: change}), types.WriteGovernance{}, nil)
}

func printPromptEntries(listed wire.PromptEntriesResult, layer string) {
	where := ""
	if listed.Host != nil {
		where = " on " + *listed.Host
	}
	_, _ = fmt.Fprintf(commands.Stdout, "prompt entries  %s%s (%s)\n\n", listed.File.Path, where, layer)
	if len(listed.Entries) == 0 {
		_, _ = fmt.Fprint(commands.Stdout, "  (none)\n")
		return
	}
	for index, entry := range listed.Entries {
		_, _ = fmt.Fprintf(commands.Stdout, "  %d. %s\n", index+1, strings.ReplaceAll(entry, "\n", "\n     "))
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
		return 0, cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	return int(parsed), nil
}

// readEntry is the words after `add` as one entry, or a refusal when they hold no text.
func readEntry(invocation cli.Invocation, words []string) (settings.PromptEntry, error) {
	entry := settings.PromptEntryFromText(strings.Join(words, " "))
	if entry == nil {
		reason := "add needs the text of an entry"
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	return *entry, nil
}

// settingsPrompt lists, adds, removes or clears the entries orch puts in the header of every task.
func settingsPrompt(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation) error {
	local := invocation.Flags.Has("--local")
	positional := invocation.Positional
	layer := "global"
	if local {
		layer = "local"
	}
	var change orchd.PromptChange
	var err error
	switch invocation.Command.Name {
	case "add":
		entry, entryErr := readEntry(invocation, positional)
		if entryErr != nil {
			return entryErr
		}
		change, err = orchd.NewPromptChangeAdd(orchd.PromptChangeAdd{Entry: string(entry)})
	case "remove":
		if len(positional) != 1 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		position, positionErr := readEntryNumber(invocation, positional[0])
		if positionErr != nil {
			return positionErr
		}
		change, err = orchd.NewPromptChangeRemove(orchd.PromptChangeRemove{Position: int64(position)})
	case "clear":
		if len(positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		change, err = orchd.NewPromptChangeClear(orchd.PromptChangeClear{})
	default:
		if len(positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		change, err = orchd.NewPromptChangeList(orchd.PromptChangeList{})
	}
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

func launchSettingsEditor(ctx context.Context, services types.Services, session *commands.SettingsSession, mode shell.SaveModeKind, runner run.Runner) error {
	client := settingsDaemon(services)
	var saveMode shell.SaveMode = shell.GlobalSaveMode{}
	var project *string
	if mode == shell.SaveModeKindLocal {
		local, err := requiredLocalManager(session)
		if err != nil {
			return err
		}
		saveMode = shell.LocalSaveMode{Local: local}
		if scope, ok := projectScopeOf(local); ok {
			directory := scope.Directory
			project = &directory
		}
	}
	layers := shell.SettingsLayers{
		Global:  session.Global,
		Project: session.Local,
		Save:    session.Save,
		Prompts: func(ctx context.Context, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
			if session.Host != nil {
				// A file path on this machine means nothing on another host.
				if kind, err := change.Kind(); err == nil && kind == orchd.PromptChangeKindSet {
					set, err := change.AsSet()
					if err != nil {
						return wire.PromptEntriesResult{}, err
					}
					set.Base = nil
					change, err = orchd.NewPromptChangeSet(set)
					if err != nil {
						return wire.PromptEntriesResult{}, err
					}
				}
			}
			return commands.CallDaemon(ctx, client, wire.PromptEntriesCall(wire.PromptEntriesParams{Host: session.Host, Project: project, Change: change}), types.WriteGovernance{}, nil)
		},
	}
	if session.Host == nil {
		layers.Signer = signerRow(ctx, client, runner)
	}
	terminal, restore, err := tui.OpenTerminal()
	if err != nil {
		return refusal.Die(util.ErrorMessage(err))
	}
	defer restore()
	if err := shell.RunSettingsEditor(ctx, layers, saveMode, commands.SetupProbes(client, session.Host).Offers, terminal); err != nil {
		return refusal.Die(util.ErrorMessage(err))
	}
	return nil
}

func switchSettingsDefaults(ctx context.Context, session *commands.SettingsSession, harness, plexer *string) (bool, error) {
	if harness != nil {
		if err := switchDefault(ctx, session, "adapter", *harness); err != nil {
			return false, err
		}
	}
	if plexer != nil {
		if err := switchDefault(ctx, session, "backend", *plexer); err != nil {
			return false, err
		}
	}
	return harness != nil || plexer != nil, nil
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

func collectSettingsProvenance(session *commands.SettingsSession, current types.OrchSettings, project types.ProjectSettings) []provenanceRow {
	// One model row per installed harness: each names models in its own vocabulary,
	// so there is no single "the model" to report.
	modelRows := make([]provenanceRow, 0, len(current.Enabled.Adapters))
	for _, harness := range current.Enabled.Adapters {
		var installed *any
		if model, ok := current.Defaults.Models[harness]; ok {
			held := any(model)
			installed = &held
		}
		resolved := settings.ResolveWithSource(settings.ResolveOptions[string]{Global: installed, Fallback: "(none)"})
		modelRows = append(modelRows, provenanceRow{Key: fmt.Sprintf("model (%s)", harness), Value: types.TextValue(resolved.Value), Source: resolved.Source, Display: resolved.Value})
	}

	provenance := []provenanceRow{}
	// Every declared setting, in the registry's own declaration order. The registry
	// is the single source of truth for a setting, and
	// that includes whether the CLI shows it at all and what it is called. A setting
	// nobody can print is a setting nobody can find.
	for _, spec := range settings.SETTINGS_REGISTRY {
		value := spec.Read(current)
		path := strings.Split(spec.Key, ".")
		installed := hasRawSetting(session.Global, path...)
		inProject := false
		if project.Values != nil {
			keys := make([]any, len(path))
			for index, part := range path {
				keys[index] = part
			}
			inProject = util.ValueAtPath(project.Values, keys) != nil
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
	return append(provenance, modelRows...)
}

// agentColumn is the last table column: who may write the row. Blank is the human alone.
const agentColumn = "agent"

func printSettingsJSON(current types.OrchSettings, provenance []provenanceRow, project types.ProjectSettings) {
	enabledSet := len(current.Enabled.Adapters) > 0 || len(current.Enabled.Backends) > 0
	out := orchjson.OrderedObject{}
	positions := map[string]int{}
	put := func(key string, entry orchd.SettingProvenance) {
		if position, present := positions[key]; present {
			out[position].Value = entry
			return
		}
		positions[key] = len(out)
		out = append(out, orchjson.OrderedField{Key: key, Value: entry})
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
	_, _ = fmt.Fprintln(commands.Stdout, orchjson.Text(out, true))
}

// printSettingsFiles prints the files the table reads: the global one, then the local one over it, and the local one's error.
func printSettingsFiles(session *commands.SettingsSession, project types.ProjectSettings) {
	_, _ = fmt.Fprintf(commands.Stdout, "%s  %s%s\n", settings.SourceLabels[types.SettingSourceGlobal], session.Global.File(), onHost(session))
	if project.File != nil {
		none := ""
		if string(project.State.Kind) == "none" {
			none = " (none yet)"
		}
		_, _ = fmt.Fprintf(commands.Stdout, "%s   %s%s\n", settings.SourceLabels[types.SettingSourceProject], *project.File, none)
	}
	if string(project.State.Kind) == "invalid" && project.State.Message != nil {
		_, _ = fmt.Fprintf(commands.Stdout, "\n  %s\n  The global settings apply until it is fixed, and a write to it is refused.\n", *project.State.Message)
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
	_, _ = fmt.Fprint(commands.Stdout, "\n")
	for _, row := range provenance {
		writable := ""
		if row.AgentWritable {
			writable = agentColumn
		}
		_, _ = fmt.Fprintf(commands.Stdout, "  %s  %s  %s  %s\n", padUTF16(row.Key, width), padUTF16(row.Display, valueWidth), padUTF16(settings.SourceLabels[row.Source], sourceWidth), writable)
	}
	_, _ = fmt.Fprintf(commands.Stdout, "\n  %s: an agent may write that row. Change it: orch settings allow|disallow <key>\n", agentColumn)
}

// printInstallSummary prints the global summary under the table: what is enabled, each harness's model lists, and the counts.
func printInstallSummary(current types.OrchSettings) {
	_, _ = fmt.Fprint(commands.Stdout, "\n")
	adapters, backends := "(none)", "(none)"
	if len(current.Enabled.Adapters) > 0 {
		adapters = strings.Join(idStrings(current.Enabled.Adapters), ", ")
	}
	if len(current.Enabled.Backends) > 0 {
		backends = strings.Join(idStrings(current.Enabled.Backends), ", ")
	}
	_, _ = fmt.Fprintf(commands.Stdout, "  enabled.adapters  %s\n", adapters)
	_, _ = fmt.Fprintf(commands.Stdout, "  enabled.backends  %s\n", backends)
	for _, harness := range current.Enabled.Adapters {
		// Two lists, never conflated: the quicklist that harness's own picker shows, then the
		// gate its spawns are held to. A model missing from the first is still launchable.
		_, _ = fmt.Fprint(commands.Stdout, modelListRow("picker", string(harness), current.Models.Preferred[harness], "(none)"))
		_, _ = fmt.Fprint(commands.Stdout, modelListRow("allowed", string(harness), settings.AllowedModelPatterns(current, harness), "(all offered)"))
	}
	_, _ = fmt.Fprintf(commands.Stdout, "  hosts               %d\n", len(current.Hosts))
	_, _ = fmt.Fprintf(commands.Stdout, "  spaces              %d\n", len(current.Spaces))
	_, _ = fmt.Fprintf(commands.Stdout, "  notify              %d\n", len(current.Notify))
}

// settingsRoot prints each resolvable setting with its winning source, sets one, or switches the active default via --harness/--plexer.
func settingsRoot(ctx context.Context, services types.DaemonClient, session *commands.SettingsSession, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	local := flags.Has("--local")
	if flags.Has("--clear") {
		if len(positional) != 1 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		return clearSingleSetting(ctx, services, session, positional[0], local)
	}
	if len(positional) == 2 {
		return setSingleSetting(ctx, services, session, positional[0], positional[1], local)
	}
	if len(positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	project, err := projectFileOf(session)
	if err != nil {
		return refusal.Die(util.ErrorMessage(err))
	}
	current := project.Settings
	switched, err := switchSettingsDefaults(ctx, session, flags.Value("--harness"), flags.Value("--plexer"))
	if err != nil || switched {
		return err
	}
	provenance := []provenanceRow{}
	for _, row := range collectSettingsProvenance(session, current, project) {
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

// CmdSettings is `orch settings` and every subcommand under it, then each harness file the settings build is brought in step.
func CmdSettings(ctx context.Context, services types.Services, args []string, runner run.Runner, prompter setup.Prompter) error {
	return runSettingsVerb(ctx, services, args, runner, prompter)
}

// runSettingsVerb runs one settings call. A bare call on a TTY opens the editor.
func runSettingsVerb(ctx context.Context, services types.Services, args []string, runner run.Runner, prompter setup.Prompter) error {
	mode, editing := SettingsEditorMode(args, util.IsTerminal(os.Stdin))
	invocation, err := commands.ParseCommand("settings", args)
	if err != nil {
		return err
	}
	host := invocation.Flags.Value("--host")
	if host != nil && (invocation.Flags.Has("--local") || (editing && mode == shell.SaveModeKindLocal)) {
		return refusal.Die("--local acts on this directory's project file, on this machine. Drop --local: orch settings --host reads and writes that host's global file.")
	}
	var directory *string
	if host == nil {
		directory = commands.ProjectDirectoryOf(services.Settings)
	}
	client := settingsDaemon(services)
	opened, err := commands.OpenSettingsSession(ctx, client, host, directory)
	if err != nil {
		return refusal.Die(util.ErrorMessage(err))
	}
	session := &opened
	if editing {
		return launchSettingsEditor(ctx, services, session, mode, runner)
	}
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
		return settingsAllow(ctx, session, invocation)
	case "disallow":
		return settingsDisallow(ctx, session, invocation)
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
	harness, err := thinkingHarness(flags.Value("--harness"))
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	if flags.Has("--clear") {
		return clearThinkingOverride(ctx, session, harness)
	}
	if len(positional) == 0 {
		return printThinking(session)
	}
	level := positional[0]
	if !policy.IsThinkingLevel(level) {
		return fmt.Errorf("unknown thinking level %s; valid levels: %s", quoted(level), strings.Join(idStrings(types.THINKING_LEVELS[:]), ", "))
	}
	return setThinking(ctx, session, harness, types.ThinkingLevel(level))
}

// thinkingHarness is the harness a thinking setting names with --harness, refused unless orch knows it.
func thinkingHarness(flag *string) (*types.AdapterId, error) {
	if flag == nil {
		return nil, nil
	}
	if shared.IsAdapterId(*flag) {
		harness := types.AdapterId(*flag)
		return &harness, nil
	}
	return nil, fmt.Errorf("unknown harness %s; known harnesses: %s", quoted(*flag), strings.Join(idStrings(types.ADAPTER_IDS[:]), ", "))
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
func defaultThinking() string {
	encoded, err := json.Marshal(settings.SettingsDefaults())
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
		level = defaultThinking()
	}
	_, _ = fmt.Fprintf(commands.Stdout, "thinking  %s\n", level)
	for _, harness := range slices.Sorted(maps.Keys(current.Defaults.ThinkingByHarness)) {
		_, _ = fmt.Fprintf(commands.Stdout, "thinking (%s)  %s\n", harness, current.Defaults.ThinkingByHarness[harness])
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
	byHarness := map[types.AdapterId]types.ThinkingLevel{}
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
		return settings.WriteRegisteredSetting(session.Global, key, value)
	}); err != nil {
		return err
	}
	_, _ = fmt.Fprint(commands.Stdout, output)
	return nil
}
