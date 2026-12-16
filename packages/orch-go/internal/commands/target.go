// Package commands provides small command-target formatting helpers.
package commands

import (
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// ResultText returns a result's text field when the result is an object whose text is a string.
func ResultText(result json.RawMessage) orchd.Optional[string] {
	var shape struct {
		Text orchd.Optional[string] `json:"text"`
	}
	if json.Unmarshal(result, &shape) != nil {
		return orchd.Optional[string]{}
	}
	return shape.Text
}
