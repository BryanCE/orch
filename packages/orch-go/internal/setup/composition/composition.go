package composition

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// idStrings is the plain strings of a typed id list, for the prompts that take strings.
func idStrings[Id ~string](ids []Id) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, string(id))
	}
	return names
}

// stringIds types a prompt's answer again; a nil answer, which is a cancel, stays nil.
func stringIds[Id ~string](values []string) []Id {
	if values == nil {
		return nil
	}
	ids := make([]Id, 0, len(values))
	for _, value := range values {
		ids = append(ids, Id(value))
	}
	return ids
}

// stringId types a prompt's single answer again; a nil answer is a cancel.
func stringId[Id ~string](value *string, err error) (Id, bool, error) {
	if err != nil || value == nil {
		var none Id
		return none, false, err
	}
	return Id(*value), true, nil
}

// resolveProviderSet resolves the setup harness set from a comma-separated flag, the multi-select wizard, or an
// error that ends setup. A nil result with no error is a cancel.
func resolveProviderSet[Id ~string](kind string, flagName string, flag orchd.Optional[string], ids []Id, interactive bool, pick func(options []Id) ([]Id, error)) ([]Id, error) {
	if flag.Set {
		list := []string{}
		seen := map[string]struct{}{}
		for _, part := range strings.Split(flag.Value, ",") {
			id := js.Trim(part)
			if id == "" {
				continue
			}
			if _, held := seen[id]; held {
				continue
			}
			seen[id] = struct{}{}
			list = append(list, id)
		}
		if len(list) == 0 {
			return nil, refusal.Die(fmt.Sprintf("%s needs at least one %s id.", flagName, kind))
		}
		return util.MapErr(list, func(id string) (Id, error) {
			return ValidateSetupFlag(kind, id, ids)
		})
	}
	if interactive {
		picked, err := pick(ids)
		if err != nil {
			return nil, err
		}
		if picked == nil {
			return nil, nil
		}
		if len(picked) == 0 {
			return nil, refusal.Die(fmt.Sprintf("Select at least one %s.", kind))
		}
		return picked, nil
	}
	return nil, refusal.Die(fmt.Sprintf("orch setup needs %s <id[,id...]> in non-interactive mode. Supported %ss: %s.", flagName, kind, strings.Join(idStrings(ids), ", ")))
}

// resolveActiveDefault picks the active default from a selected set: the sole member, the flag or
// non-interactive first entry, or a prompt. The second result is false on cancel.
func resolveActiveDefault[Id ~string](selected []Id, flagProvided bool, interactive bool, pick func(options []Id) (Id, bool, error)) (Id, bool, error) {
	if len(selected) == 1 || flagProvided || !interactive {
		return selected[0], true, nil
	}
	return pick(selected)
}

// resolveModelAssignments resolves repeatable model flags to the selected harnesses without crossing vocabularies.
func resolveModelAssignments(flags []string, harnesses []types.AdapterId) (map[types.AdapterId]string, error) {
	assignments := make(map[types.AdapterId]string)
	bare := []string{}
	for _, value := range flags {
		if !strings.Contains(value, "=") {
			bare = append(bare, value)
		}
	}
	if len(bare) > 0 && len(harnesses) != 1 {
		return nil, newSetupFlagError(fmt.Sprintf("--model %s is ambiguous across selected harnesses; write --model <harness>=<spec> (selected: %s).", bare[0], joinAdapters(harnesses)))
	}
	for _, value := range flags {
		if err := assignModelFlag(assignments, value, harnesses); err != nil {
			return nil, err
		}
	}
	return assignments, nil
}

// assignModelFlag records one --model value: a bare model goes to the first selected harness, and a
// `harness=model` value goes to the harness it names.
func assignModelFlag(assignments map[types.AdapterId]string, value string, harnesses []types.AdapterId) error {
	separator := strings.Index(value, "=")
	if separator == -1 {
		if len(harnesses) > 0 {
			assignments[harnesses[0]] = value
		}
		return nil
	}
	harnessName := value[:separator]
	model := value[separator+1:]
	harness := findSelectedHarness(harnessName, harnesses)
	if harness == nil {
		return newSetupFlagError(fmt.Sprintf("--model %s names unselected harness %q; selectable harnesses: %s.", value, harnessName, joinAdapters(harnesses)))
	}
	if model == "" {
		return newSetupFlagError(fmt.Sprintf("--model %s needs a model after \"=\".", value))
	}
	if _, held := assignments[*harness]; held {
		return newSetupFlagError(fmt.Sprintf("--model for harness %s was provided more than once.", *harness))
	}
	assignments[*harness] = model
	return nil
}

// findSelectedHarness returns the selected harness with the given name, or nil when none has it.
func findSelectedHarness(name string, harnesses []types.AdapterId) *types.AdapterId {
	for index := range harnesses {
		if string(harnesses[index]) == name {
			return &harnesses[index]
		}
	}
	return nil
}

func joinAdapters(ids []types.AdapterId) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, string(id))
	}
	return strings.Join(names, ", ")
}

// HarnessOffer is what one harness offers, as orchd reports it: the models it lists, the one it suggests,
// and whether it takes a compaction point.
type HarnessOffer = orchd.HarnessCatalogue

// HarnessOffers asks orchd, which runs the adapters, what these harnesses offer.
type HarnessOffers func(ctx context.Context, harnesses []types.AdapterId) ([]HarnessOffer, error)

// ModelChoicesWithOffers is what the model resolution decided, with the offers it read.
type ModelChoicesWithOffers struct {
	types.HarnessModelChoices
	Offers map[string]HarnessOffer
}

// ResolveHarnessModels resolves a model flag for EVERY selected harness without crossing vocabularies.
// Explicit `harness=model` entries target only that harness; a bare model is used only when exactly one
// harness is selected. A nil result with no error is a cancel.
func ResolveHarnessModels(ctx context.Context, p setup.Prompter, current *types.OrchSettings, offers HarnessOffers, flags []string, harnesses []types.AdapterId, interactive bool) (*ModelChoicesWithOffers, error) {
	choices := types.HarnessModelChoices{Defaults: make(map[types.AdapterId]string), Preferred: make(map[types.AdapterId][]string), Allowed: make(map[types.AdapterId][]string)}
	readOffers := map[string]HarnessOffer{}
	listed := offers
	if interactive {
		listed = Announced(offers, p)
	}
	assignments, err := resolveModelAssignments(flags, harnesses)
	if err != nil {
		return nil, err
	}
	for _, id := range harnesses {
		offer, err := ReadHarnessCatalogue(ctx, id, listed)
		if err != nil {
			return nil, err
		}
		readOffers[string(id)] = offer
		ok, err := chooseHarnessModels(p, current, id, offer, assignments, interactive, &choices)
		if err != nil || !ok {
			return nil, err
		}
	}
	return &ModelChoicesWithOffers{HarnessModelChoices: choices, Offers: readOffers}, nil
}

// chooseHarnessModels records one harness's default model, and when the operator is picking, its allowed
// list, which is also its quicklist. The bool is false on cancel.
func chooseHarnessModels(p setup.Prompter, current *types.OrchSettings, id types.AdapterId, offer HarnessOffer, assignments map[types.AdapterId]string, interactive bool, choices *types.HarnessModelChoices) (bool, error) {
	flag, flagged := assignments[id]
	targeted := orchd.Maybe(flag, flagged)
	var recorded orchd.Optional[string]
	if current != nil {
		value, kept := current.Defaults.Models[id]
		recorded = orchd.Maybe(value, kept)
	}
	chosen, ok, err := resolveDefaultModel(p, defaultModelRequest{flag: targeted, harnessID: id, suggested: offer.Suggested, offered: offer.Models, interactive: interactive, recorded: recorded})
	if err != nil || !ok {
		return false, err
	}
	// Blank means the harness is not ready; leaving it unrecorded is what lets setup finish and
	// `orch settings models --harness=<id>` fill it in once the harness can enumerate.
	if chosen != "" {
		choices.Defaults[id] = chosen
	}
	if !interactive || len(offer.Models) == 0 {
		return true, nil
	}
	// ONE list per harness: the models it may spawn, which is also the quicklist its own picker cycles.
	var held []string
	if current != nil {
		held = current.Models.Allowed[id]
	}
	allowed, err := setup.SelectAllowedModels(p, string(id), offer.Models, held)
	if err != nil {
		return false, err
	}
	if allowed == nil {
		return false, nil
	}
	choices.Allowed[id] = allowed
	choices.Preferred[id] = allowed
	return true, nil
}

// councilPickers are the two questions the council picker asks of one harness: which models sit, and the
// thinking level each one runs at. A nil answer is a cancel.
type councilPickers struct {
	Models   func(ctx context.Context, harness types.AdapterId, launchable []orchd.HarnessModel, recorded []string) ([]string, error)
	Thinking func(ctx context.Context, harness types.AdapterId, spec string, initial string) (*string, error)
}

// CouncilPickersOn binds both council questions to one prompter.
func CouncilPickersOn(p setup.Prompter) councilPickers {
	return councilPickers{
		Models: func(_ context.Context, harness types.AdapterId, launchable []orchd.HarnessModel, recorded []string) ([]string, error) {
			return setup.SelectCouncilModels(p, string(harness), launchable, recorded)
		},
		Thinking: func(_ context.Context, harness types.AdapterId, spec string, initial string) (*string, error) {
			return setup.SelectMemberThinking(p, string(harness), spec, initial)
		},
	}
}

// ResolveCouncilModels picks the council's lineup harness by harness: the members, from the models that
// harness lists and may launch, then each member's thinking level, which starts on the level recorded
// for it or on the one a launch of that harness would get. A harness with nothing to offer keeps what is
// recorded for it. A nil result with no error is a cancel.
func ResolveCouncilModels(ctx context.Context, current types.OrchSettings, offers HarnessOffers, harnesses []types.AdapterId, pick councilPickers) (map[types.AdapterId][]string, error) {
	lineup := overlaid(current.Council.Models, nil)
	for _, id := range harnesses {
		offer, err := ReadHarnessCatalogue(ctx, id, offers)
		if err != nil {
			return nil, err
		}
		launchable := filterLaunchableModels(current, id, offer.Models)
		if len(launchable) == 0 {
			continue
		}
		recorded, keys := readRecordedThinking(lineup[id])
		picked, err := pick.Models(ctx, id, launchable, keys)
		if err != nil {
			return nil, err
		}
		if picked == nil {
			return nil, nil
		}
		members, ok, err := pickCouncilMembers(ctx, current, id, picked, launchable, recorded, pick)
		if err != nil || !ok {
			return nil, err
		}
		if len(members) > 0 {
			lineup[id] = members
		} else {
			delete(lineup, id)
		}
	}
	return lineup, nil
}

// filterLaunchableModels keeps the listed models that the settings allow this harness to launch.
func filterLaunchableModels(current types.OrchSettings, id types.AdapterId, models []orchd.HarnessModel) []orchd.HarnessModel {
	launchable := []orchd.HarnessModel{}
	for _, model := range models {
		if placement.IsAllowedModel(current, id, model) {
			launchable = append(launchable, model)
		}
	}
	return launchable
}

// readRecordedThinking maps each recorded model's bare name to the thinking suffix it carries, and returns
// the bare names in the order they were recorded.
func readRecordedThinking(models []string) (map[string]string, []string) {
	recorded := map[string]string{}
	keys := []string{}
	for _, model := range models {
		split := policy.SplitThinkingSuffix(model)
		if _, held := recorded[split.Bare]; !held {
			keys = append(keys, split.Bare)
		}
		thinking := ""
		if split.Thinking.Set {
			thinking = string(split.Thinking.Value)
		}
		recorded[split.Bare] = thinking
	}
	return recorded, keys
}

// pickCouncilMembers asks the thinking level of each picked model and returns the lineup members. The bool
// is false on cancel.
func pickCouncilMembers(ctx context.Context, current types.OrchSettings, id types.AdapterId, picked []string, launchable []orchd.HarnessModel, recorded map[string]string, pick councilPickers) ([]string, bool, error) {
	members := []string{}
	for _, spec := range picked {
		suffix := readRecordedSuffix(findLaunchableModel(launchable, spec), recorded)
		level, err := pick.Thinking(ctx, id, spec, resolveStartingThinking(current, id, suffix))
		if err != nil {
			return nil, false, err
		}
		if level == nil {
			return nil, false, nil
		}
		members = append(members, policy.ModelSpec(spec, orchd.Some(*level)))
	}
	return members, true, nil
}

// findLaunchableModel returns the launchable model with the given spec, or the bare spec when the harness
// did not list it.
func findLaunchableModel(launchable []orchd.HarnessModel, spec string) orchd.HarnessModel {
	for _, model := range launchable {
		if model.Spec == spec {
			return model
		}
	}
	return orchd.HarnessModel{Spec: spec}
}

// readRecordedSuffix is the recorded thinking of the first of the model's names that has one, or empty.
func readRecordedSuffix(listed orchd.HarnessModel, recorded map[string]string) string {
	for _, name := range placement.ModelNames(listed) {
		if thinking, held := recorded[name]; held && thinking != "" {
			return thinking
		}
	}
	return ""
}

// resolveStartingThinking is the thinking level a council member starts on: its recorded suffix, else the
// level a launch of this harness would get.
func resolveStartingThinking(current types.OrchSettings, id types.AdapterId, suffix string) string {
	thinkingByHarness := map[string]string{}
	for harness, setting := range current.Defaults.ThinkingByHarness {
		thinkingByHarness[string(harness)] = string(setting)
	}
	resolved := policy.ResolveThinking(policy.ThinkingResolutionInput{
		ModelSuffix: suffix,
		Harness:     string(id),
		Settings: policy.ThinkingSettings{Defaults: policy.ThinkingDefaults{
			Thinking:          orchd.ThinkingLevel(current.Defaults.Thinking),
			ThinkingByHarness: thinkingByHarness,
		}},
	})
	return string(resolved)
}

// emptyCatalogueHint tells the operator how to make an installed-but-signed-out harness usable, and what
// to run afterwards. Skipping the model prompt is silent otherwise: an empty list looks like orch forgot to ask.
func emptyCatalogueHint(harnessID string, signIn orchd.Optional[string]) string {
	return strings.Join([]string{
		fmt.Sprintf("Hey - %s is installed but lists no models, so it has nothing to spawn with.", harnessID),
		"It is not signed in yet, not configured, or its login went stale. No model was recorded for it.",
		"To fix it: " + shared.SignedOutFix(harnessID, signIn),
	}, "\n")
}

// Announced wraps harness offers with progress and empty-catalogue messages on the prompter.
func Announced(offers HarnessOffers, p setup.Prompter) HarnessOffers {
	return func(ctx context.Context, harnesses []types.AdapterId) ([]HarnessOffer, error) {
		for _, id := range harnesses {
			p.LogStep(fmt.Sprintf("asking %s which models it can run...", id))
		}
		listed, err := offers(ctx, harnesses)
		if err != nil {
			return nil, err
		}
		for _, offer := range listed {
			if len(offer.Models) > 0 {
				p.LogStep(fmt.Sprintf("%s lists %d models", offer.Id, len(offer.Models)))
			} else {
				p.LogWarning(emptyCatalogueHint(string(offer.Id), offer.SignIn))
			}
		}
		return listed, nil
	}
}

// ReadHarnessCatalogue asks one harness what it can run.
func ReadHarnessCatalogue(ctx context.Context, harnessID types.AdapterId, offers HarnessOffers) (HarnessOffer, error) {
	listed, err := offers(ctx, []types.AdapterId{harnessID})
	if err != nil {
		return HarnessOffer{}, err
	}
	if len(listed) == 0 {
		return HarnessOffer{}, fmt.Errorf("orchd reported nothing for %s", harnessID)
	}
	return listed[0], nil
}

// defaultModelRequest is what the model spawns of ONE harness launch on is resolved from.
type defaultModelRequest struct {
	flag        orchd.Optional[string]
	harnessID   types.AdapterId
	suggested   orchd.Optional[string]
	offered     []orchd.HarnessModel
	interactive bool
	recorded    orchd.Optional[string]
}

// resolveDefaultModel resolves the model: `--model=`, else a pick from what that harness reports it can
// run, else its own default when non-interactive. The pick opens on the recorded default, so Enter keeps
// it. The bool is false when the user cancels; the string is empty when the harness offers nothing and the
// operator named nothing either.
func resolveDefaultModel(p setup.Prompter, request defaultModelRequest) (string, bool, error) {
	// A harness listing nothing is not signed in. ReadHarnessCatalogue already said so; asking for a model
	// it cannot resolve would only record a broken one.
	if !request.flag.Set && len(request.offered) == 0 {
		return "", true, nil
	}
	chosen, ok, err := chooseDefaultModel(p, request)
	if err != nil || !ok {
		return "", false, err
	}
	if chosen == "" {
		return "", true, nil
	}
	if err := placement.AssertModelListed(request.harnessID, request.offered, chosen); err != nil {
		return "", false, refusal.Die(err.Error())
	}
	return chosen, true, nil
}

// chooseDefaultModel is the model a harness launch gets before it is checked: the flag, the operator's pick,
// the suggestion, or the first offered model. The bool is false on cancel; the string is empty when nothing
// applies.
func chooseDefaultModel(p setup.Prompter, request defaultModelRequest) (string, bool, error) {
	switch {
	case request.flag.Set:
		return request.flag.Value, true, nil
	case request.interactive:
		opening := request.recorded
		if !opening.Set {
			opening = request.suggested
		}
		picked, err := setup.SelectDefaultModel(p, string(request.harnessID), request.offered, opening)
		if err != nil {
			return "", false, err
		}
		if !picked.Set {
			return "", false, nil
		}
		return picked.Value, true, nil
	case request.suggested.Set && request.suggested.Value != "":
		return request.suggested.Value, true, nil
	case len(request.offered) > 0:
		return request.offered[0].Spec, true, nil
	}
	return "", true, nil
}

// RecordHarnessModels records what a model pick chose. Each map merges over what settings.json holds, so a
// harness the pick never asked about keeps every list it had.
func RecordHarnessModels(ctx context.Context, reg *settings.Registry, manager types.SettingsManager, current types.OrchSettings, chosen types.HarnessModelChoices) error {
	if err := settings.WriteSettingsModels(reg, ctx, manager, overlaid(current.Defaults.Models, chosen.Defaults)); err != nil {
		return err
	}
	if err := settings.WriteSettingsPreferredModels(reg, ctx, manager, overlaid(current.Models.Preferred, chosen.Preferred)); err != nil {
		return err
	}
	return settings.WriteSettingsAllowedModels(reg, ctx, manager, overlaid(current.Models.Allowed, chosen.Allowed))
}

// overlaid is a new per-harness map: base, with each entry of over put on top.
func overlaid[V any](base, over map[types.AdapterId]V) map[types.AdapterId]V {
	merged := make(map[types.AdapterId]V, len(base)+len(over))
	maps.Copy(merged, base)
	maps.Copy(merged, over)
	return merged
}

// resolveRuntime resolves the declared JS runtime from `--runtime`, the wizard, or the no-preference value.
// Never inferred from PATH or from the runtime orch itself is executing under. The bool is false on cancel.
func resolveRuntime(flag orchd.Optional[string], interactive bool, pick func() (runtime.OrchRuntime, bool, error)) (runtime.OrchRuntime, bool, error) {
	if flag.Set {
		runtime, err := ValidateSetupFlag("runtime", flag.Value, orchd.OrchRuntimeValues)
		return runtime, err == nil, err
	}
	// Non-interactive expresses no preference, and the recorded value for no preference is node.
	if !interactive {
		return runtime.DefaultRuntime, true, nil
	}
	return pick()
}

// modelListsNote is what each of a harness's two model lists was recorded as: the quicklist its own picker
// shows, and the gate its spawns are held to. Neither is the other, so both are named.
func modelListsNote(preferred []string, allowed []string) string {
	quicklist := "none"
	if len(preferred) > 0 {
		quicklist = fmt.Sprint(len(preferred))
	}
	gate := "all offered"
	if len(allowed) > 0 {
		gate = fmt.Sprint(len(allowed))
	}
	return "  picker: " + quicklist + ", allowed: " + gate
}

// RecordComposition persists the composition selections (runtime, installed sets, active defaults) to settings.json.
func RecordComposition(ctx context.Context, reg *settings.Registry, manager types.SettingsManager, runtime runtime.OrchRuntime, adapters []types.AdapterId, defaultAdapter types.AdapterId, backends []types.BackendId, defaultBackend types.BackendId, models types.HarnessModelChoices) error {
	if err := persistComposition(ctx, reg, manager, runtime, adapters, defaultAdapter, backends, defaultBackend, models); err != nil {
		return err
	}
	_, err := os.Stdout.WriteString(buildCompositionSummary(manager, runtime, adapters, defaultAdapter, backends, defaultBackend, models))
	return err
}

// persistComposition writes the composition selections to settings.json, in the order the file requires.
func persistComposition(ctx context.Context, reg *settings.Registry, manager types.SettingsManager, runtime runtime.OrchRuntime, adapters []types.AdapterId, defaultAdapter types.AdapterId, backends []types.BackendId, defaultBackend types.BackendId, models types.HarnessModelChoices) error {
	// Record the runtime FIRST: it is a required key with no default, so no other write can produce a
	// valid file until it is present.
	if err := settings.WriteSettingsRuntime(reg, ctx, manager, runtime); err != nil {
		return err
	}
	// Then the installed sets: WriteSettingsDefault validates the default against them.
	if err := settings.WriteSettingsEnabled(reg, ctx, manager, settings.SettingsEnabled{Adapters: adapters, Backends: backends}); err != nil {
		return err
	}
	if err := settings.WriteSettingsDefault(reg, ctx, manager, "adapter", string(defaultAdapter)); err != nil {
		return err
	}
	if err := settings.WriteSettingsDefault(reg, ctx, manager, "backend", string(defaultBackend)); err != nil {
		return err
	}
	// Every launch path resolves its harness's model from here. An install without one fails at the first spawn.
	if err := settings.WriteSettingsModels(reg, ctx, manager, models.Defaults); err != nil {
		return err
	}
	// Two independent lists, two writers: the quicklist a harness shows in its own picker, and the gate its
	// spawns are held to.
	if err := settings.WriteSettingsPreferredModels(reg, ctx, manager, models.Preferred); err != nil {
		return err
	}
	if err := settings.WriteSettingsAllowedModels(reg, ctx, manager, models.Allowed); err != nil {
		return err
	}
	// Seed the complete live settings tree only after composition writes have landed.
	return settings.WriteSettingsFullTree(reg, ctx, manager)
}

// buildCompositionSummary is the report of the selection just recorded: one line per setting, and a model
// line per installed harness.
func buildCompositionSummary(manager types.SettingsManager, runtime runtime.OrchRuntime, adapters []types.AdapterId, defaultAdapter types.AdapterId, backends []types.BackendId, defaultBackend types.BackendId, models types.HarnessModelChoices) string {
	var text strings.Builder
	text.WriteString("Selection recorded in " + string(manager.File()) + ":\n")
	suffix := ""
	if runtime == "deno" {
		suffix = "  (sandboxed shims)"
	}
	text.WriteString("  runtime           = " + string(runtime) + suffix + "\n")
	text.WriteString("  adapters          = " + joinAdapters(adapters) + "\n")
	text.WriteString("  default adapter   = " + string(defaultAdapter) + "\n")
	backendNames := make([]string, 0, len(backends))
	for _, backend := range backends {
		backendNames = append(backendNames, string(backend))
	}
	text.WriteString("  backends          = " + strings.Join(backendNames, ", ") + "\n")
	text.WriteString("  default backend   = " + string(defaultBackend) + "\n")
	for _, id := range adapters {
		pad := 11 - len(id)
		if pad < 0 {
			pad = 0
		}
		model, held := models.Defaults[id]
		if !held {
			model = "(none)"
		}
		note := modelListsNote(models.Preferred[id], settings.AllowlistWithDefault(models.Allowed[id], orchd.Maybe(model, held)))
		text.WriteString("  model (" + string(id) + ")" + strings.Repeat(" ", pad) + " = " + model + note + "\n")
	}
	return text.String()
}

// SetupComposition is what setup resolved.
type SetupComposition struct {
	Runtime        runtime.OrchRuntime
	Adapters       []types.AdapterId
	DefaultAdapter types.AdapterId
	Backends       []types.BackendId
	DefaultBackend types.BackendId
	Models         types.HarnessModelChoices
}

// PlexerProbe is what orchd found of the plexers on this machine.
type PlexerProbe struct {
	Available   map[string]struct{}
	Recommended map[string]struct{}
}

// SetupProbes is what the setup wizard asks orchd: what each harness offers, and which plexers are on this machine.
type SetupProbes struct {
	Offers  HarnessOffers
	Plexers func(ctx context.Context) (PlexerProbe, error)
}

// ResolveSetupComposition resolves every selection setup records. A nil result with no error is a cancel.
func ResolveSetupComposition(ctx context.Context, p setup.Prompter, current *types.OrchSettings, probes SetupProbes, options SetupOptions) (*SetupComposition, error) {
	runtime, ok, err := resolveRuntime(options.RuntimeFlag, options.Interactive, func() (runtime.OrchRuntime, bool, error) {
		return stringId[runtime.OrchRuntime](setup.SelectRuntime(p))
	})
	if err != nil || !ok {
		return nil, err
	}
	adapters, defaultAdapter, ok, err := resolveHarnessChoice(p, options)
	if err != nil || !ok {
		return nil, err
	}
	backends, defaultBackend, ok, err := resolveBackendChoice(p, options, probePlexersOnce(ctx, probes.Plexers))
	if err != nil || !ok {
		return nil, err
	}
	models, err := ResolveHarnessModels(ctx, p, current, probes.Offers, options.ModelFlags, adapters, options.Interactive)
	if err != nil {
		return nil, err
	}
	if models == nil {
		return nil, nil
	}
	return &SetupComposition{Runtime: runtime, Adapters: adapters, DefaultAdapter: defaultAdapter, Backends: backends, DefaultBackend: defaultBackend, Models: models.HarnessModelChoices}, nil
}

// resolveHarnessChoice picks the installed harnesses and the default among them. The bool is false on cancel.
func resolveHarnessChoice(p setup.Prompter, options SetupOptions) ([]types.AdapterId, types.AdapterId, bool, error) {
	adapters, err := resolveProviderSet("adapter", "--harness", options.AdapterFlag, orchd.AdapterIdValues, options.Interactive, func(ids []types.AdapterId) ([]types.AdapterId, error) {
		picked, err := setup.SelectAdapters(p, idStrings(ids))
		return stringIds[types.AdapterId](picked), err
	})
	if err != nil || adapters == nil {
		return nil, "", false, err
	}
	defaultAdapter, ok, err := resolveActiveDefault(adapters, options.AdapterFlag.Set, options.Interactive, func(ids []types.AdapterId) (types.AdapterId, bool, error) {
		return stringId[types.AdapterId](setup.SelectDefaultAdapter(p, idStrings(ids)))
	})
	if err != nil || !ok {
		return nil, "", false, err
	}
	return adapters, defaultAdapter, true, nil
}

// resolveBackendChoice picks the plexers and the default among them. The bool is false on cancel.
func resolveBackendChoice(p setup.Prompter, options SetupOptions, readPlexers func() (PlexerProbe, error)) ([]types.BackendId, types.BackendId, bool, error) {
	backends, err := resolveProviderSet("backend", "--plexer", options.BackendFlag, orchd.BackendIdValues, options.Interactive, func(ids []types.BackendId) ([]types.BackendId, error) {
		probed, err := readPlexers()
		if err != nil {
			return nil, err
		}
		picked, err := setup.SelectBackends(p, idStrings(ids), probed.Available, probed.Recommended)
		return stringIds[types.BackendId](picked), err
	})
	if err != nil || backends == nil {
		return nil, "", false, err
	}
	defaultBackend, ok, err := resolveActiveDefault(backends, options.BackendFlag.Set, options.Interactive, func(ids []types.BackendId) (types.BackendId, bool, error) {
		probed, err := readPlexers()
		if err != nil {
			return "", false, err
		}
		return stringId[types.BackendId](setup.SelectDefaultBackend(p, idStrings(ids), probed.Recommended))
	})
	if err != nil || !ok {
		return nil, "", false, err
	}
	return backends, defaultBackend, true, nil
}

// probePlexersOnce returns a reader that asks orchd for the plexers on first use and reuses the answer.
func probePlexersOnce(ctx context.Context, probe func(ctx context.Context) (PlexerProbe, error)) func() (PlexerProbe, error) {
	var plexers *PlexerProbe
	return func() (PlexerProbe, error) {
		if plexers == nil {
			probed, err := probe(ctx)
			if err != nil {
				return PlexerProbe{}, err
			}
			plexers = &probed
		}
		return *plexers, nil
	}
}

// CompositionUnrecorded is true while setup has never recorded a harness selection. The caller passes the
// current settings, nil for an absent file, because an absent file means "run the wizard", not an error.
func CompositionUnrecorded(current *types.OrchSettings) bool {
	return current == nil || !current.Defaults.Adapter.Set || current.Defaults.Adapter.Value == ""
}
