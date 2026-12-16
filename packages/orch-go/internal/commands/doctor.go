package commands

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// failExit makes only a genuine failure exit non-zero. A warning names a situational condition
// (outside a session, stale daemon code, a dead presence dir) that does not mean the install is
// broken, so it is reported but never fails the command's exit code.
func failExit(results []orchd.CheckFinding) error {
	for _, result := range results {
		if string(result.Status) == "fail" {
			return ExitStatus(orchd.ExitCodeFailure)
		}
	}
	return nil
}

// AskDoctor runs doctor's checks in orchd, which checks itself and this machine; with fix, its fixes too.
func AskDoctor(ctx context.Context, out *output.Output, services types.DaemonClient, params wire.DoctorParams) (wire.DoctorResult, error) {
	timeout := MachineMs(services)
	return AskDaemon(ctx, out, services, wire.DoctorCall(params), &timeout)
}

// unreachedOrchd is the one check the CLI answers itself: whether it reached orchd, which runs every other.
func unreachedOrchd(err error) orchd.CheckFinding {
	return orchd.CheckFinding{Id: "orchd-reach", Label: "orchd reach", Status: "fail", Detail: "this CLI could not reach orchd: " + err.Error()}
}

func currentProjectRoot(getenv func(string) string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return util.ProjectRoot(getenv, cwd), nil
}

func runInteractiveDoctor(ctx context.Context, out *output.Output, initial []orchd.CheckFinding, services types.DaemonClient, prompter setup.Prompter) error {
	results := initial
	setup.RenderDoctorResults(out, results)
	selected, err := setup.PickFixes(ctx, prompter, fixableFindings(results))
	if err != nil {
		return err
	}
	// A nil selection is a cancelled menu; an empty one chose nothing.
	if selected == nil {
		return nil
	}
	if len(selected) > 0 {
		results, err = applyChosenFixes(ctx, out, services, results, selected)
		if err != nil {
			return err
		}
		setup.RenderDoctorResults(out, results)
	}
	return failExit(results)
}

// isDestructive reports whether a fix destroys something and so is never applied from the menu.
func isDestructive(fix *orchd.CheckFix) bool {
	return fix.Destructive.Set && fix.Destructive.Value
}

// fixableFindings are the findings that offer a fix, as the fix menu lists them.
func fixableFindings(results []orchd.CheckFinding) []setup.FixableFinding {
	fixable := []setup.FixableFinding{}
	for _, r := range results {
		if r.Fix != nil {
			fixable = append(fixable, setup.FixableFinding{ID: types.CheckId(r.Id), Label: r.Label, Description: r.Fix.Description, Destructive: isDestructive(r.Fix)})
		}
	}
	return fixable
}

// applyChosenFixes applies the chosen fixes that are not destructive, and returns the findings after.
func applyChosenFixes(ctx context.Context, out *output.Output, services types.DaemonClient, results []orchd.CheckFinding, selected []string) ([]orchd.CheckFinding, error) {
	toApply := []string{}
	for _, r := range results {
		if r.Fix != nil && !isDestructive(r.Fix) && slices.Contains(selected, r.Id) {
			toApply = append(toApply, r.Id)
		}
	}
	plural := "es"
	if len(toApply) == 1 {
		plural = ""
	}
	root, err := currentProjectRoot(services.Getenv)
	if err != nil {
		return nil, err
	}
	answer, err := setup.WithSpinner(fmt.Sprintf("Applying %d fix%s...", len(toApply), plural), "fixes applied", func() (wire.DoctorResult, error) {
		return AskDoctor(ctx, out, services, wire.DoctorParams{Fix: true, Only: toApply, Project: root})
	})
	if err != nil {
		return nil, err
	}
	return answer.Results, nil
}

// doctorReport is what `orch doctor --json` prints.
type doctorReport struct {
	Results []orchd.CheckFinding `json:"results"`
	Changes []string             `json:"changes"`
}

// CmdDoctor checks the install and, on request, fixes it.
func CmdDoctor(ctx context.Context, out *output.Output, services types.DaemonClient, args []string, prompter setup.Prompter) error {
	invocation, err := parseNoPositionals("doctor", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	json := flags.Has("--json")
	yes := flags.Has("--yes")
	// A TTY session that did not demand json or an unattended -y apply gets the interactive fix menu
	// (bare `doctor` and `doctor --fix` both land here).
	interactive := !json && !yes && util.IsTerminal(os.Stdin)
	// Unattended: -y (or --fix with no TTY to prompt on) applies every fix, and every fix those uncover.
	fix := !interactive && (flags.Has("--fix") || yes)
	root, err := currentProjectRoot(services.Getenv)
	if err != nil {
		return err
	}
	answer, err := AskDoctor(ctx, out, services, wire.DoctorParams{Fix: fix, Project: root})
	if err != nil {
		answer = wire.DoctorResult{Results: []orchd.CheckFinding{unreachedOrchd(err)}, Changes: []string{}}
	}
	if interactive {
		return runInteractiveDoctor(ctx, out, answer.Results, services, prompter)
	}
	results, changes := answer.Results, answer.Changes
	if json {
		if err := PrintJSON(out, doctorReport{Results: results, Changes: changes}, true); err != nil {
			return err
		}
	} else {
		printDoctorReport(out, results, changes)
	}
	return failExit(results)
}

// printDoctorReport prints the findings as a table, then the changes the fixes made.
func printDoctorReport(out *output.Output, results []orchd.CheckFinding, changes []string) {
	rows := make([][]string, len(results))
	for i, r := range results {
		rows[i] = []string{strings.ToUpper(string(r.Status)), r.Label, r.Detail}
	}
	out.Print(text.RenderTable([]string{"STATUS", "CHECK", "DETAIL"}, rows, []int{8, 24}) + "\n")
	if len(changes) == 0 {
		return
	}
	lines := make([]string, len(changes))
	for i, c := range changes {
		lines[i] = "  - " + c
	}
	out.Print("Changes made:\n" + strings.Join(lines, "\n") + "\n")
}
