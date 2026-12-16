package setup_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

type scriptedPrompter struct {
	answers []string
	multi   [][]string
	calls   int
}

func (p *scriptedPrompter) next() (*string, error) {
	if p.calls >= len(p.answers) {
		return nil, errors.New("no scripted answer")
	}
	answer := p.answers[p.calls]
	p.calls++
	return &answer, nil
}
func (p *scriptedPrompter) PromptText(context.Context, string, *string) (orchd.Optional[string], error) {
	if p.calls >= len(p.answers) {
		return orchd.Optional[string]{}, errors.New("no scripted answer")
	}
	p.calls++
	return orchd.Some(p.answers[p.calls-1]), nil
}
func (p *scriptedPrompter) PromptSelect(context.Context, string, []setup.PromptOption, *string) (*string, error) {
	return p.next()
}
func (p *scriptedPrompter) PromptAutocomplete(context.Context, string, []setup.PromptOption, *string, int) (*string, error) {
	return p.next()
}
func (p *scriptedPrompter) PromptMultiselect(context.Context, string, []setup.PromptOption) ([]string, error) {
	if p.calls >= len(p.multi) {
		return nil, errors.New("no scripted answer")
	}
	answer := p.multi[p.calls]
	p.calls++
	return answer, nil
}
func (p *scriptedPrompter) PromptAutocompleteMultiselect(context.Context, string, []setup.PromptOption, int) ([]string, error) {
	if p.calls >= len(p.multi) {
		return nil, errors.New("no scripted answer")
	}
	answer := p.multi[p.calls]
	p.calls++
	return answer, nil
}
func (p *scriptedPrompter) LogStep(string)    {}
func (p *scriptedPrompter) LogWarning(string) {}

func TestWizardPrompting(t *testing.T) {
	p := &scriptedPrompter{answers: []string{"deno", "claude", "backend", "model", "high"}}
	wizardRuntimeAndBackendPicks(t, p)
	wizardModelAndThinkingPicks(t, p)
}

// wizardRuntimeAndBackendPicks checks the runtime, default adapter and default backend prompts, in the order the scripted answers are consumed.
func wizardRuntimeAndBackendPicks(t *testing.T, p *scriptedPrompter) {
	selected, err := setup.SelectRuntime(context.Background(), p)
	if err != nil || selected == nil || *selected != "deno" {
		t.Fatalf("SelectRuntime = %v, %v", selected, err)
	}
	selected, err = setup.SelectDefaultAdapter(context.Background(), p, []string{"claude"})
	if err != nil || selected == nil || *selected != "claude" {
		t.Fatalf("SelectDefaultAdapter = %v, %v", selected, err)
	}
	selected, err = setup.SelectDefaultBackend(context.Background(), p, []string{"backend"}, map[string]struct{}{})
	if err != nil || selected == nil || *selected != "backend" {
		t.Fatalf("SelectDefaultBackend = %v, %v", selected, err)
	}
}

// wizardModelAndThinkingPicks checks the default model and member thinking prompts, in the order the scripted answers are consumed.
func wizardModelAndThinkingPicks(t *testing.T, p *scriptedPrompter) {
	model := orchd.HarnessModel{Spec: "model"}
	chosen, err := setup.SelectDefaultModel(context.Background(), p, "claude", []orchd.HarnessModel{model}, orchd.Some("model:high"))
	if err != nil || chosen != orchd.Some("model:high") {
		t.Fatalf("SelectDefaultModel = %v, %v", chosen, err)
	}
	selected, err := setup.SelectMemberThinking(context.Background(), p, "claude", "model", "high")
	if err != nil || selected == nil || *selected != "high" {
		t.Fatalf("SelectMemberThinking = %v, %v", selected, err)
	}
}

func TestWizardMultiselectUsesScriptedAnswers(t *testing.T) {
	p := &scriptedPrompter{multi: [][]string{{"claude"}, {"backend"}, {"model"}, {"desktop"}}}
	wizardAdapterAndBackendMultiselect(t, p)
	wizardModelAndNotifierMultiselect(t, p)
}

// wizardAdapterAndBackendMultiselect checks the adapter and backend multiselects, in the order the scripted answers are consumed.
func wizardAdapterAndBackendMultiselect(t *testing.T, p *scriptedPrompter) {
	got, err := setup.SelectAdapters(context.Background(), p, []string{"claude"})
	if err != nil || len(got) != 1 || got[0] != "claude" {
		t.Fatalf("SelectAdapters = %v, %v", got, err)
	}
	got, err = setup.SelectBackends(context.Background(), p, []string{"backend"}, map[string]struct{}{}, map[string]struct{}{})
	if err != nil || len(got) != 1 || got[0] != "backend" {
		t.Fatalf("SelectBackends = %v, %v", got, err)
	}
}

// wizardModelAndNotifierMultiselect checks the allowed-model and notifier multiselects, in the order the scripted answers are consumed.
func wizardModelAndNotifierMultiselect(t *testing.T, p *scriptedPrompter) {
	models := []orchd.HarnessModel{{Spec: "model"}}
	picked, err := setup.SelectAllowedModels(context.Background(), p, "claude", models, []string{"model"})
	if err != nil || len(picked) != 1 || picked[0] != "model" {
		t.Fatalf("SelectAllowedModels = %v, %v", picked, err)
	}
	got, err := setup.SelectNotifiers(context.Background(), p, []orchd.NotifierChoice{{Id: "desktop", Label: "Desktop", Available: true}})
	if err != nil || len(got) != 1 || got[0] != "desktop" {
		t.Fatalf("SelectNotifiers = %v, %v", got, err)
	}
}

// catalogueOf is a harness catalogue of count models, named model-0 on.
func catalogueOf(count int) []orchd.HarnessModel {
	models := make([]orchd.HarnessModel, count)
	for index := range models {
		models[index] = orchd.HarnessModel{Spec: fmt.Sprintf("model-%d", index)}
	}
	return models
}

func TestEveryPickerRefusesAnAnswerThatWasNotOffered(t *testing.T) {
	const refusal = "prompt returned a value that was not one of the offered choices: ghost"
	small, large := catalogueOf(2), catalogueOf(setup.ModelPickerMaxItems+1)
	pickers := map[string]func(p setup.Prompter) error{
		"default model, select": func(p setup.Prompter) error {
			_, err := setup.SelectDefaultModel(context.Background(), p, "claude", small, orchd.Optional[string]{})
			return err
		},
		"default model, autocomplete": func(p setup.Prompter) error {
			_, err := setup.SelectDefaultModel(context.Background(), p, "claude", large, orchd.Optional[string]{})
			return err
		},
		"allowed models, multiselect": func(p setup.Prompter) error {
			_, err := setup.SelectAllowedModels(context.Background(), p, "claude", small, nil)
			return err
		},
		"allowed models, autocomplete": func(p setup.Prompter) error {
			_, err := setup.SelectAllowedModels(context.Background(), p, "claude", large, nil)
			return err
		},
		"fixes": func(p setup.Prompter) error {
			_, err := setup.PickFixes(context.Background(), p, []setup.FixableFinding{{ID: "stale-link", Label: "Stale link", Description: "relink"}})
			return err
		},
	}
	for name, pick := range pickers {
		t.Run(name, func(t *testing.T) {
			err := pick(&scriptedPrompter{answers: []string{"ghost"}, multi: [][]string{{"ghost"}}})
			if err == nil || err.Error() != refusal {
				t.Fatalf("picker answered %v, want %q", err, refusal)
			}
		})
	}
}

func TestPickFixesAsksNothingWhenNothingIsFixable(t *testing.T) {
	picked, err := setup.PickFixes(context.Background(), &scriptedPrompter{}, nil)
	if err != nil || picked == nil || len(picked) != 0 {
		t.Fatalf("PickFixes = %v, %v", picked, err)
	}
}
