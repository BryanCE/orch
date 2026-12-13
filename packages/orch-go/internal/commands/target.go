// Package commands provides small command-target formatting helpers.
package commands

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// Die refuses a command with the given message.
func Die(message string) error { return refusal.Die(message) }

// FirstNonEmptyText returns the first non-empty value, or an empty string.
func FirstNonEmptyText(values ...*string) string {
	for _, value := range values {
		if value != nil && *value != "" {
			return *value
		}
	}
	return ""
}

// ResultText returns a result's text field when it is a string.
func ResultText(value any) *string {
	if !util.IsRecord(value) {
		return nil
	}
	text, ok := value.(map[string]any)["text"].(string)
	if !ok {
		return nil
	}
	return &text
}
