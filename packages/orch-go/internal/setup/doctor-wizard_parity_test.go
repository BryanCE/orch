package setup_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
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
