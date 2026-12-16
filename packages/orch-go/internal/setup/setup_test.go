package setup_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
)

type fakePrompter struct{ selected []string }

func (p fakePrompter) PromptText(context.Context, string, *string) (orchd.Optional[string], error) {
	return orchd.Some(" answer "), nil
}
func (p fakePrompter) PromptSelect(context.Context, string, []setup.PromptOption, *string) (*string, error) {
	value := "a"
	return &value, nil
}
func (p fakePrompter) PromptAutocomplete(context.Context, string, []setup.PromptOption, *string, int) (*string, error) {
	value := "a"
	return &value, nil
}
func (p fakePrompter) PromptMultiselect(context.Context, string, []setup.PromptOption) ([]string, error) {
	return p.selected, nil
}
func (p fakePrompter) PromptAutocompleteMultiselect(context.Context, string, []setup.PromptOption, int) ([]string, error) {
	return p.selected, nil
}
func (fakePrompter) LogStep(string)    {}
func (fakePrompter) LogWarning(string) {}

func TestPrompterWrappers(t *testing.T) {
	p := fakePrompter{selected: []string{"a"}}
	text, err := setup.PromptText(context.Background(), p, "text", nil)
	if err != nil || text != orchd.Some("answer") {
		t.Fatalf("PromptText: %v %v", text, err)
	}
	values, err := setup.PromptMultiselect(context.Background(), p, "select", []setup.PromptOption{{Value: "a"}})
	if err != nil || len(values) != 1 {
		t.Fatalf("PromptMultiselect: %v %v", values, err)
	}
}
