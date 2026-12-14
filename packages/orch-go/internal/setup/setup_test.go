package setup

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type fakePrompter struct{ selected []string }

func (p fakePrompter) PromptText(string, *string) (*string, error) {
	value := " answer "
	return &value, nil
}
func (p fakePrompter) PromptSelect(string, []PromptOption, *string) (*string, error) {
	value := "a"
	return &value, nil
}
func (p fakePrompter) PromptAutocomplete(string, []PromptOption, *string, int) (*string, error) {
	value := "a"
	return &value, nil
}
func (p fakePrompter) PromptMultiselect(string, []PromptOption) ([]string, error) {
	return p.selected, nil
}
func (p fakePrompter) PromptAutocompleteMultiselect(string, []PromptOption, int) ([]string, error) {
	return p.selected, nil
}
func (fakePrompter) LogStep(string)    {}
func (fakePrompter) LogWarning(string) {}

func TestIOParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/io.ts") {
		switch c.Fn {
		case "ValidatePromptSelection":
			value := parity.Arg[string](t, c, 0)
			options := parity.Arg[[]string](t, c, 1)
			_, err := ValidatePromptSelection(value, options)
			var got any
			if err != nil {
				got = err
			} else {
				got = value
			}
			parity.Same(t, c, got)
		case "ValidatePromptSelections":
			values := parity.Arg[[]string](t, c, 0)
			options := parity.Arg[[]string](t, c, 1)
			got, err := ValidatePromptSelections(values, options)
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "IdOptions":
			parity.Same(t, c, IdOptions(parity.Arg[[]string](t, c, 0)))
		case "withSpinner":
			start, stop := parity.Arg[string](t, c, 0), parity.Arg[string](t, c, 1)
			if string(c.Result) == `"result"` {
				got, err := WithSpinner(start, stop, func() (string, error) { return "result", nil })
				if err != nil {
					t.Fatal(err)
				}
				parity.Same(t, c, got)
				continue
			}
			_, err := WithSpinner(start, stop, func() (string, error) { return "", errors.New("failed") })
			parity.Same(t, c, err)
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

func TestNotifierParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/notifiers.ts") {
		switch c.Fn {
		case "CollectRequiredConfig":
			config, missing := CollectRequiredConfig(parity.Arg[[]types.NotifierConfigField](t, c, 0), parity.Arg[NotifierConfig](t, c, 1))
			if len(missing) > 0 {
				parity.Same(t, c, struct {
					Ok      bool     `json:"ok"`
					Missing []string `json:"missing"`
				}{false, missing})
			} else {
				parity.Same(t, c, struct {
					Ok     bool           `json:"ok"`
					Config NotifierConfig `json:"config"`
				}{true, config})
			}
		case "RenderNotifyEntry":
			id := parity.Arg[string](t, c, 0)
			got, err := RenderNotifyEntry(id, parity.Arg[NotifierConfig](t, c, 1))
			if err != nil {
				parity.Same(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "BuildSelectedNotifyEntries":
			parity.Same(t, c, BuildSelectedNotifyEntries(parity.Arg[[]NotifierSelection](t, c, 0)))
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

func TestPrompterWrappers(t *testing.T) {
	p := fakePrompter{selected: []string{"a"}}
	text, err := PromptText(p, "text", nil)
	if err != nil || text == nil || *text != "answer" {
		t.Fatalf("PromptText: %v %v", text, err)
	}
	values, err := PromptMultiselect(p, "select", []PromptOption{{Value: "a"}})
	if err != nil || len(values) != 1 {
		t.Fatalf("PromptMultiselect: %v %v", values, err)
	}
}
