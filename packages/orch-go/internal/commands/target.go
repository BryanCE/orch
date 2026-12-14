// Package commands provides small command-target formatting helpers.
package commands

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
)

// Die refuses a command with the given message.
func Die(message string) error { return refusal.Die(message) }

// ResultText returns a result's text field when the result is an object whose text is a string.
func ResultText(result json.RawMessage) *string {
	var shape struct {
		Text *string `json:"text"`
	}
	if json.Unmarshal(result, &shape) != nil {
		return nil
	}
	return shape.Text
}
