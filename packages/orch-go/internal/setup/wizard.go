package setup

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const modelPickerMaxItems = 15

// SelectRuntime picks the JS runtime this install executes under. All three are supported: orch's code is runtime-agnostic, so run it with whichever you have. The one real differentiator is deno's sandbox — under deno the harness shims get scoped filesystem access, an enumerated env allowlist, and no network at all. orch does NOT probe PATH here; the recorded value is always a selection, never inferred from what happens to be installed. Nil on cancel.
func SelectRuntime(ctx context.Context, p Prompter) (*string, error) {
	runtimes := orchd.OrchRuntimeValues
	options := make([]PromptOption, len(runtimes))
	for i, runtime := range runtimes {
		options[i] = PromptOption{Value: string(runtime), Label: string(runtime)}
	}
	initial := string(runtime.DefaultRuntime)
	return PromptSelect(ctx, p, "JS runtime for this orch install - node: the default, most widely present; deno: sandboxed shims (scoped fs + env, no network); bun: fastest startup", options, &initial)
}

// SetupIntro marks the beginning of the interactive setup.
func SetupIntro() {}

// SetupOutro ends the interactive setup with its message, closing the prompts' bar on out.
func SetupOutro(out io.Writer, message string) error {
	_, err := io.WriteString(out, gray(markBarEnd)+"  "+message+"\n\n")
	return err
}

// SelectAdapters multi-selects every harness to set up; nil when the user cancels.
func SelectAdapters(ctx context.Context, p Prompter, adapters []string) ([]string, error) {
	return PromptMultiselect(ctx, p, "Select the harnesses you use (space to toggle)", idOptionsWithHint(adapters, false, orchd.Optional[string]{}))
}

// SelectDefaultAdapter picks the default harness among the selected set; nil when the user cancels.
func SelectDefaultAdapter(ctx context.Context, p Prompter, selected []string) (*string, error) {
	return PromptSelect(ctx, p, "Default harness for new spawns", idOptions(selected), nil)
}

// SelectBackends multi-selects the backends in use, pre-checking those orchd found on this machine and the recommended ones. Nil when the user cancels.
func SelectBackends(ctx context.Context, p Prompter, backends []string, detected, recommended map[string]struct{}) ([]string, error) {
	options := make([]PromptOption, len(backends))
	for i, id := range backends {
		hint := ""
		if _, ok := recommended[id]; ok {
			hint = "recommended"
		}
		checked := false
		_, isDetected := detected[id]
		_, isRecommended := recommended[id]
		checked = isDetected || isRecommended
		options[i] = PromptOption{Value: id, Label: id, Hint: orchd.Some(hint), Checked: orchd.Some(checked)}
	}
	return PromptMultiselect(ctx, p, "Select the backends you use (space to toggle)", options)
}

// SelectDefaultBackend picks the default backend among the selected set; nil when the user cancels.
func SelectDefaultBackend(ctx context.Context, p Prompter, selected []string, recommended map[string]struct{}) (*string, error) {
	var initial *string
	for i := range selected {
		if _, ok := recommended[selected[i]]; ok {
			initial = &selected[i]
			break
		}
	}
	return PromptSelect(ctx, p, "Default backend for new spawns", idOptions(selected), initial)
}

// SelectDefaultModel picks the model one harness's spawns launch on, from the models that harness reports it can run. Callers must hold a non-empty catalogue; a harness enumerating nothing is warned about, never prompted for. Nil on cancel.
func SelectDefaultModel(ctx context.Context, p Prompter, harnessID types.AdapterId, offered []orchd.HarnessModel, suggested orchd.Optional[string]) (orchd.Optional[string], error) {
	if len(offered) == 0 {
		return orchd.Optional[string]{}, fmt.Errorf("%s enumerated no models", harnessID)
	}
	specs, options := modelOptions(offered)
	initial := specs[0]
	var restored orchd.Optional[string]
	if suggested.Set {
		bare := policy.SplitThinkingSuffix(suggested.Value).Bare
		for _, spec := range specs {
			if spec == bare {
				initial = bare
				restored = suggested
				break
			}
		}
	}
	mode := "select"
	message := "Default model for " + string(harnessID) + " spawns"
	if len(offered) > modelPickerMaxItems {
		mode = "autocomplete"
		message = fmt.Sprintf("Default model for %s spawns (%d available; type to search or browse)", string(harnessID), len(offered))
	}
	var answer *string
	var err error
	if mode == "autocomplete" {
		answer, err = promptAutocomplete(ctx, p, message, options, &initial, modelPickerMaxItems)
	} else {
		answer, err = PromptSelect(ctx, p, message, options, &initial)
	}
	if err != nil || answer == nil {
		return orchd.Optional[string]{}, err
	}
	selected := *answer
	if restored.Set && restored.Value != "" && policy.SplitThinkingSuffix(restored.Value).Bare == selected {
		return restored, nil
	}
	return orchd.Some(selected), nil
}

// SelectAllowedModels multi-selects the models a harness may launch. pi and omp also cycle them in their own picker. Empty means every model that harness offers stays allowed. A harness that enumerates nothing has nothing to choose from, so it is skipped. Nil on cancel.
func SelectAllowedModels(ctx context.Context, p Prompter, harnessID types.AdapterId, offered []orchd.HarnessModel, already []string) ([]string, error) {
	return pickFromCatalogue(ctx, p, harnessID, "Models "+string(harnessID)+" may spawn", "none = allow all", offered, already)
}

// SelectCouncilModels multi-selects the models of one harness that sit on a council, one member per model. The caller offers only what that harness may launch. Empty seats nobody from it. Nil on cancel.
func SelectCouncilModels(ctx context.Context, p Prompter, harnessID types.AdapterId, offered []orchd.HarnessModel, already []string) ([]string, error) {
	return pickFromCatalogue(ctx, p, harnessID, "Council members on "+string(harnessID)+", one per model", "none = no member on "+string(harnessID), offered, already)
}

func modelOptions(offered []orchd.HarnessModel) ([]string, []PromptOption) {
	specs := make([]string, len(offered))
	options := make([]PromptOption, len(offered))
	for i, model := range offered {
		specs[i] = model.Spec
		label := model.Spec
		if model.Label != "" {
			label = model.Label + " · " + model.Spec
		}
		options[i] = PromptOption{Value: model.Spec, Label: label}
	}
	return specs, options
}

// pickFromCatalogue is one multi-select over a harness's catalogue. A nil answer is a cancel; a pick
// of nothing is an empty list.
func pickFromCatalogue(ctx context.Context, p Prompter, harnessID types.AdapterId, message string, none string, offered []orchd.HarnessModel, already []string) ([]string, error) {
	if len(offered) == 0 {
		return []string{}, nil
	}
	checked := checkedEntrySet(already)
	if unlisted := unlistedEntries(already, offered); len(unlisted) > 0 {
		p.LogWarning(string(harnessID) + " no longer lists " + strings.Join(unlisted, ", ") + ". Pick its current name below; this pick replaces the old one.")
	}
	_, options := modelOptions(offered)
	markCheckedOptions(options, offered, checked)
	message = addPickerHint(message, len(offered), none)
	if len(offered) > modelPickerMaxItems {
		return promptAutocompleteMultiselect(ctx, p, message, options, modelPickerMaxItems)
	}
	return PromptMultiselect(ctx, p, message, options)
}

// checkedEntrySet collects the entries already chosen, for marking the matching options checked.
func checkedEntrySet(already []string) map[string]struct{} {
	checked := make(map[string]struct{}, len(already))
	for _, entry := range already {
		checked[entry] = struct{}{}
	}
	return checked
}

// unlistedEntries returns the already-chosen entries that no offered model matches.
func unlistedEntries(already []string, offered []orchd.HarnessModel) []string {
	unlisted := []string{}
	for _, entry := range already {
		if !entryListedBy(entry, offered) {
			unlisted = append(unlisted, entry)
		}
	}
	return unlisted
}

// entryListedBy reports whether any offered model's name matches the entry pattern.
func entryListedBy(entry string, offered []orchd.HarnessModel) bool {
	for _, model := range offered {
		for _, name := range modelNames(model) {
			if settings.MatchesModelPattern([]string{entry}, name) {
				return true
			}
		}
	}
	return false
}

// markCheckedOptions sets each option's checked state from whether any of its model names was already chosen.
func markCheckedOptions(options []PromptOption, offered []orchd.HarnessModel, checked map[string]struct{}) {
	for i, model := range offered {
		isChecked := false
		for _, name := range modelNames(model) {
			if _, ok := checked[name]; ok {
				isChecked = true
			}
		}
		options[i].Checked = orchd.Some(isChecked)
	}
}

// addPickerHint appends the search or toggle hint to the prompt message, by how many models are offered.
func addPickerHint(message string, count int, none string) string {
	if count > modelPickerMaxItems {
		return message + fmt.Sprintf(" (%d available; type to search or browse, %s)", count, none)
	}
	return message + " (space to toggle, " + none + ")"
}

// SelectMemberThinking picks the thinking effort one council member runs at, starting on the level it has now. Nil on cancel.
func SelectMemberThinking(ctx context.Context, p Prompter, harnessID types.AdapterId, model string, current string) (*string, error) {
	levels := []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}
	options := idOptions(levels)
	return PromptSelect(ctx, p, fmt.Sprintf("Thinking level for the %s member on %s", model, harnessID), options, &current)
}

// ChooseInstalls multi-selects which missing prerequisites to install; nil when the user cancels, an empty slice when none are missing.
func ChooseInstalls(ctx context.Context, p Prompter, missing []InstallChoice) ([]string, error) {
	options := make([]PromptOption, len(missing))
	for i, item := range missing {
		options[i] = PromptOption{Value: item.Bin, Label: item.Bin, Hint: orchd.Some(item.Cmd)}
	}
	return PromptMultiselect(ctx, p, "Select installations", options)
}

// notifierPromptOptions builds notifier rows; unavailable integrations stay visible but cannot be selected.
func notifierPromptOptions(choices []orchd.NotifierChoice) []PromptOption {
	options := make([]PromptOption, len(choices))
	for i, choice := range choices {
		label := choice.Label
		var disabled orchd.Optional[bool]
		if !choice.Available {
			label += " (unavailable)"
			disabled = orchd.Some(true)
		}
		hint := ""
		if !choice.Available {
			hint = choice.Remediation
		}
		checked := false
		options[i] = PromptOption{Value: choice.Id, Label: label, Hint: orchd.Some(hint), Checked: orchd.Some(checked), Disabled: disabled}
	}
	return options
}

// SelectNotifiers multi-selects notifiers to configure (none pre-checked); nil when the user cancels.
func SelectNotifiers(ctx context.Context, p Prompter, choices []orchd.NotifierChoice) ([]string, error) {
	return PromptMultiselect(ctx, p, "Configure notifiers (space to toggle)", notifierPromptOptions(choices))
}

// InstallChoice is a missing prerequisite with its install command.
type InstallChoice struct {
	Bin string
	Cmd string
}

func idOptionsWithHint(ids []string, checked bool, hint orchd.Optional[string]) []PromptOption {
	options := make([]PromptOption, len(ids))
	for i, id := range ids {
		selected := checked
		options[i] = PromptOption{Value: id, Label: id, Hint: hint, Checked: orchd.Some(selected)}
	}
	return options
}

func modelNames(model orchd.HarnessModel) []string {
	values := []string{model.Spec}
	if model.Resolved != "" {
		values = append(values, model.Resolved)
	}
	return values
}
