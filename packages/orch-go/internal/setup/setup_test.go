package setup

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type fakePrompter struct{ selected []string }

func (p fakePrompter) PromptText(string, *string) (orchd.Optional[string], error) {
	return orchd.Some(" answer "), nil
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
			_, err := validatePromptSelection(value, options)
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
			got, err := validatePromptSelections(values, options)
			if err != nil {
				parity.SameError(t, c, err)
			} else {
				parity.Same(t, c, got)
			}
		case "IdOptions":
			parity.Same(t, c, idOptions(parity.Arg[[]string](t, c, 0)))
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
			parity.SameError(t, c, err)
		default:
			t.Fatalf("unknown call %s", c.Fn)
		}
	}
}

func TestNotifierParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/setup/notifiers.ts") {
		switch c.Fn {
		case "CollectRequiredConfig":
			config, missing := collectRequiredConfig(parity.Arg[[]orchd.NotifierField](t, c, 0), parity.Arg[NotifierConfig](t, c, 1))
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
			got, err := renderNotifyEntry(id, parity.Arg[NotifierConfig](t, c, 1))
			if err != nil {
				parity.SameError(t, c, err)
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
	if err != nil || text != orchd.Some("answer") {
		t.Fatalf("PromptText: %v %v", text, err)
	}
	values, err := PromptMultiselect(p, "select", []PromptOption{{Value: "a"}})
	if err != nil || len(values) != 1 {
		t.Fatalf("PromptMultiselect: %v %v", values, err)
	}
}
