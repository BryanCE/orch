package setup

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RenderDoctorResults prints one colored line per check: green ok, yellow warn, red fail, dim skip.
func RenderDoctorResults(out *output.Output, results []orchd.CheckFinding) {
	colors := map[string]string{"ok": "\x1b[32m", "warn": "\x1b[33m", "fail": "\x1b[31m", "skip": "\x1b[2m"}
	for _, result := range results {
		status := strings.ToUpper(string(result.Status))
		line := fmt.Sprintf("%s%-5s\x1b[0m  %-24s  %s\n", colors[string(result.Status)], status, result.Label, result.Detail)
		out.Print(line)
	}
}

// PickFixes multi-selects fixable findings; nil means cancellation and an empty slice means none are fixable.
func PickFixes(ctx context.Context, p Prompter, fixable []FixableFinding) ([]string, error) {
	options := make([]PromptOption, len(fixable))
	for i, finding := range fixable {
		label := finding.Label
		checked := true
		if finding.Destructive {
			label = "! " + label + " (deletes data)"
			checked = false
		}
		hint := finding.Description
		options[i] = PromptOption{Value: string(finding.ID), Label: label, Hint: orchd.Some(hint), Checked: orchd.Some(checked)}
	}
	return PromptMultiselect(ctx, p, "Select fixes to apply (destructive ones are unchecked - review before selecting)", options)
}

// FixableFinding is a doctor finding that offers a selectable fix.
type FixableFinding struct {
	ID          types.CheckId `json:"id"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
	Destructive bool          `json:"destructive,omitempty"`
}
