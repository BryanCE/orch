package setup

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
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
func (p *scriptedPrompter) PromptText(string, *string) (*string, error) { return p.next() }
func (p *scriptedPrompter) PromptSelect(string, []PromptOption, *string) (*string, error) {
	return p.next()
}
func (p *scriptedPrompter) PromptAutocomplete(string, []PromptOption, *string, int) (*string, error) {
	return p.next()
}
func (p *scriptedPrompter) PromptMultiselect(string, []PromptOption) ([]string, error) {
	if p.calls >= len(p.multi) {
		return nil, errors.New("no scripted answer")
	}
	answer := p.multi[p.calls]
	p.calls++
	return answer, nil
}
func (p *scriptedPrompter) PromptAutocompleteMultiselect(string, []PromptOption, int) ([]string, error) {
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
	selected, err := SelectRuntime(p)
	if err != nil || selected == nil || *selected != "deno" {
		t.Fatalf("SelectRuntime = %v, %v", selected, err)
	}
	selected, err = SelectDefaultAdapter(p, []string{"claude"})
	if err != nil || selected == nil || *selected != "claude" {
		t.Fatalf("SelectDefaultAdapter = %v, %v", selected, err)
	}
	selected, err = SelectDefaultBackend(p, []string{"backend"}, map[string]struct{}{})
	if err != nil || selected == nil || *selected != "backend" {
		t.Fatalf("SelectDefaultBackend = %v, %v", selected, err)
	}
	model := orchd.HarnessModel{Spec: "model"}
	selected, err = SelectDefaultModel(p, "claude", []orchd.HarnessModel{model}, stringPointer("model:high"))
	if err != nil || selected == nil || *selected != "model:high" {
		t.Fatalf("SelectDefaultModel = %v, %v", selected, err)
	}
	selected, err = SelectMemberThinking(p, "claude", "model", "high")
	if err != nil || selected == nil || *selected != "high" {
		t.Fatalf("SelectMemberThinking = %v, %v", selected, err)
	}
}

func TestWizardMultiselectUsesScriptedAnswers(t *testing.T) {
	p := &scriptedPrompter{multi: [][]string{{"claude"}, {"backend"}, {"model"}, {"desktop"}}}
	got, err := SelectAdapters(p, []string{"claude"})
	if err != nil || len(got) != 1 || got[0] != "claude" {
		t.Fatalf("SelectAdapters = %v, %v", got, err)
	}
	got, err = SelectBackends(p, []string{"backend"}, map[string]struct{}{}, map[string]struct{}{})
	if err != nil || len(got) != 1 || got[0] != "backend" {
		t.Fatalf("SelectBackends = %v, %v", got, err)
	}
	models := []orchd.HarnessModel{{Spec: "model"}}
	picked, err := SelectAllowedModels(p, "claude", models, []string{"model"})
	if err != nil || len(picked) != 1 || picked[0] != "model" {
		t.Fatalf("SelectAllowedModels = %v, %v", picked, err)
	}
	got, err = SelectNotifiers(p, []orchd.NotifierChoice{{Id: "desktop", Label: "Desktop", Available: true}})
	if err != nil || len(got) != 1 || got[0] != "desktop" {
		t.Fatalf("SelectNotifiers = %v, %v", got, err)
	}
}

func TestWizardParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/wizard.ts") {
		switch c.Fn {
		case "NotifierPromptOptions":
			choices := parity.Arg[[]orchd.NotifierChoice](t, c, 0)
			parity.Same(t, c, NotifierPromptOptions(choices))
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

func stringPointer(value string) *string { return &value }
