package shell

import (
	"context"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EditModels picks each enabled harness's default and allowed models from what the harness lists,
// the same picker orch settings models runs, so a model row never takes a name no harness knows.
func EditModels(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	fmt.Fprint(os.Stdout, tui.ClearScreen)
	target := EditTarget(session)
	current, err := target.Current()
	if err != nil {
		return err
	}
	chosen, err := composition.ResolveHarnessModels(ctx, sessionPrompter{ctx: ctx, session: session}, &current, offers, nil, current.Enabled.Adapters, true)
	if err != nil {
		return err
	}
	if chosen == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	status := fmt.Sprintf("models saved to %s %s", settings.LayerLabel(target), target.File())
	return ApplyWrite(ctx, session, editing.Focused.Spec.Key, func() error {
		return composition.RecordHarnessModels(ctx, target, current, chosen.HarnessModelChoices)
	}, status)
}

// sessionPrompter answers the setup prompts on this editor's screen, the way every other settings prompt does.
type sessionPrompter struct {
	ctx     context.Context
	session *Session
}

// optionNotes is what each option's label and hint add beside its value.
func optionNotes(options []setup.PromptOption) ([]string, map[string]string) {
	values := make([]string, len(options))
	notes := make(map[string]string, len(options))
	for i, option := range options {
		values[i] = option.Value
		note := ""
		if option.Label != option.Value {
			note = option.Label
		}
		if option.Hint != nil && *option.Hint != "" {
			if note != "" {
				note += " - "
			}
			note += *option.Hint
		}
		if note != "" {
			notes[option.Value] = note
		}
	}
	return values, notes
}

// checkedOptions are the values of the options that start checked.
func checkedOptions(options []setup.PromptOption) []string {
	checked := []string{}
	for _, option := range options {
		if option.Checked != nil && *option.Checked {
			checked = append(checked, option.Value)
		}
	}
	return checked
}

// PromptText asks for one line of text.
func (p sessionPrompter) PromptText(message string, suggested *string) (*string, error) {
	initial := ""
	if suggested != nil {
		initial = *suggested
	}
	return AskValue(p.ctx, p.session, message, initial, nil, nil)
}

// PromptSelect picks one option.
func (p sessionPrompter) PromptSelect(_ string, options []setup.PromptOption, initial *string) (*string, error) {
	values, notes := optionNotes(options)
	return AskChoice(p.ctx, p.session, values, initial, notes)
}

// PromptAutocomplete picks one option; the list already fits the screen's filter-free picker.
func (p sessionPrompter) PromptAutocomplete(message string, options []setup.PromptOption, initial *string, _ int) (*string, error) {
	return p.PromptSelect(message, options, initial)
}

// PromptMultiselect checks any number of options. Nil on cancel.
func (p sessionPrompter) PromptMultiselect(_ string, options []setup.PromptOption) ([]string, error) {
	values, _ := optionNotes(options)
	return AskMulti(p.ctx, p.session, values, checkedOptions(options))
}

// PromptAutocompleteMultiselect checks any number of options. Nil on cancel.
func (p sessionPrompter) PromptAutocompleteMultiselect(message string, options []setup.PromptOption, _ int) ([]string, error) {
	return p.PromptMultiselect(message, options)
}

// modelSpecs are the specs a harness lists.
func modelSpecs(offered []orchd.HarnessModel) []string {
	specs := make([]string, len(offered))
	for i, model := range offered {
		specs[i] = model.Spec
	}
	return specs
}

// SelectDefaultModel picks the model a harness launches on, opening on initial. Nil on cancel.
func (p sessionPrompter) SelectDefaultModel(ctx context.Context, _ string, offered []orchd.HarnessModel, initial *string) (*string, error) {
	return AskChoice(ctx, p.session, modelSpecs(offered), initial, nil)
}

// SelectAllowedModels picks the models a harness may spawn, opening on held. Nil on cancel.
func (p sessionPrompter) SelectAllowedModels(ctx context.Context, _ string, offered []orchd.HarnessModel, held []string) ([]string, error) {
	return AskMulti(ctx, p.session, modelSpecs(offered), held)
}
