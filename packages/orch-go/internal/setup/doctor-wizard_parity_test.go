package setup

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type wizardParityPrompter struct {
	options []PromptOption
}

func (p *wizardParityPrompter) PromptText(string, *string) (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}
func (p *wizardParityPrompter) PromptSelect(string, []PromptOption, *string) (*string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) PromptAutocomplete(string, []PromptOption, *string, int) (*string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) PromptMultiselect(_ string, options []PromptOption) ([]string, error) {
	p.options = options
	return []string{}, nil
}
func (p *wizardParityPrompter) PromptAutocompleteMultiselect(string, []PromptOption, int) ([]string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) LogStep(string)    {}
func (p *wizardParityPrompter) LogWarning(string) {}

func TestDoctorWizardParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/setup/doctor-wizard.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "PickFixes":
				findings := parity.Arg[[]FixableFinding](t, call, 0)
				prompter := &wizardParityPrompter{}
				if _, err := PickFixes(prompter, findings); err != nil {
					t.Fatalf("PickFixes: %v", err)
				}
				shaped := make([]map[string]any, 0, len(prompter.options))
				for _, option := range prompter.options {
					checked := !option.Checked.Set || option.Checked.Value
					shaped = append(shaped, map[string]any{
						"value":   option.Value,
						"label":   option.Label,
						"hint":    option.Hint,
						"checked": checked,
					})
				}
				parity.Same(t, call, shaped)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
