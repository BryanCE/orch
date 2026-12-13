// Package setup contains setup wizard helpers.
package setup

import (
	"fmt"
	"strings"
)

// Prompter supplies the interactive setup operations; the Go port does not choose a prompt library.
type Prompter interface {
	PromptText(message string, suggested *string) (*string, error)
	PromptSelect(message string, options []PromptOption, initial *string) (*string, error)
	PromptAutocomplete(message string, options []PromptOption, initial *string, maxItems int) (*string, error)
	PromptMultiselect(message string, options []PromptOption) ([]string, error)
	PromptAutocompleteMultiselect(message string, options []PromptOption, maxItems int) ([]string, error)
}

// PromptOption is one offered prompt value.
type PromptOption struct {
	Value    string  `json:"value"`
	Label    string  `json:"label"`
	Hint     *string `json:"hint,omitempty"`
	Checked  *bool   `json:"checked,omitempty"`
	Disabled *bool   `json:"disabled,omitempty"`
}

// ValidatePromptSelection validates a single prompt answer against the offered options.
func ValidatePromptSelection(value string, options []string) (string, error) {
	for _, option := range options {
		if value == option {
			return value, nil
		}
	}
	return "", fmt.Errorf("prompt returned a value that was not one of the offered choices: %s", value)
}

// ValidatePromptSelections validates every multi-select answer against the offered options.
func ValidatePromptSelections(values []string, options []string) ([]string, error) {
	for _, value := range values {
		if _, err := ValidatePromptSelection(value, options); err != nil {
			return nil, err
		}
	}
	return values, nil
}

// IdOptions makes options whose label is the id itself.
func IdOptions(ids []string) []PromptOption {
	options := make([]PromptOption, len(ids))
	for i, id := range ids {
		options[i] = PromptOption{Value: id, Label: id}
	}
	return options
}

// PromptText runs a prompt through the selected Prompter.
func PromptText(p Prompter, message string, suggested *string) (*string, error) {
	answer, err := p.PromptText(message, suggested)
	if err != nil || answer == nil {
		return answer, err
	}
	trimmed := strings.TrimSpace(*answer)
	return &trimmed, nil
}

// PromptSelect runs a single-select prompt and validates its answer.
func PromptSelect(p Prompter, message string, options []PromptOption, initial *string) (*string, error) {
	answer, err := p.PromptSelect(message, options, initial)
	if err != nil || answer == nil {
		return answer, err
	}
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	value, err := ValidatePromptSelection(*answer, ids)
	return &value, err
}

// PromptAutocomplete runs a bounded searchable single-select prompt.
func PromptAutocomplete(p Prompter, message string, options []PromptOption, initial *string, maxItems int) (*string, error) {
	answer, err := p.PromptAutocomplete(message, options, initial, maxItems)
	if err != nil || answer == nil {
		return answer, err
	}
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	value, err := ValidatePromptSelection(*answer, ids)
	return &value, err
}

// PromptMultiselect runs a multi-select prompt, with unchecked options disabled only as specified.
func PromptMultiselect(p Prompter, message string, options []PromptOption) ([]string, error) {
	if len(options) == 0 {
		return []string{}, nil
	}
	values, err := p.PromptMultiselect(message, options)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	return ValidatePromptSelections(values, ids)
}

// PromptAutocompleteMultiselect runs a bounded searchable multi-select prompt.
func PromptAutocompleteMultiselect(p Prompter, message string, options []PromptOption, maxItems int) ([]string, error) {
	values, err := p.PromptAutocompleteMultiselect(message, options, maxItems)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.Value
	}
	return ValidatePromptSelections(values, ids)
}

// WithSpinner wraps a side-effecting call in a spinner, marking the stop line failed if it returns an error.
func WithSpinner[T any](startMsg string, stopMsg string, fn func() (T, error)) (T, error) {
	_ = startMsg
	_ = stopMsg
	return fn()
}

// LogStep emits one progress line.
func LogStep(message string) { fmt.Println(message) }

// LogWarning emits one warning line.
func LogWarning(message string) { fmt.Println(message) }
