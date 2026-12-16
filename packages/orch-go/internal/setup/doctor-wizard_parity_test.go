package setup_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type wizardParityPrompter struct {
	options []setup.PromptOption
}

func (p *wizardParityPrompter) PromptText(string, *string) (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}
func (p *wizardParityPrompter) PromptSelect(string, []setup.PromptOption, *string) (*string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) PromptAutocomplete(string, []setup.PromptOption, *string, int) (*string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) PromptMultiselect(_ string, options []setup.PromptOption) ([]string, error) {
	p.options = options
	return []string{}, nil
}
func (p *wizardParityPrompter) PromptAutocompleteMultiselect(string, []setup.PromptOption, int) ([]string, error) {
	return nil, nil
}
func (p *wizardParityPrompter) LogStep(string)    {}
func (p *wizardParityPrompter) LogWarning(string) {}

func TestDoctorWizardParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/setup/doctor-wizard.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "PickFixes":
				findings := parity.Arg[[]setup.FixableFinding](t, call, 0)
				prompter := &wizardParityPrompter{}
				if _, err := setup.PickFixes(prompter, findings); err != nil {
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
