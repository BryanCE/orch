package commands

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// IsTerminal reports whether a file is a terminal.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// failExit makes only a genuine failure exit non-zero. A warning names a situational condition
// (outside a session, stale daemon code, a dead presence dir) that does not mean the install is
// broken, so it is reported but never fails the command's exit code.
func failExit(results []orchd.CheckFinding) {
	for _, result := range results {
		if string(result.Status) == "fail" {
			ExitCode = 1
			return
		}
	}
}

// AskDoctor runs doctor's checks in orchd, which checks itself and this machine; with fix, its fixes too.
func AskDoctor(ctx context.Context, services types.DaemonClient, params wire.DoctorParams) (wire.DoctorResult, error) {
	timeout := TimeoutMs(services, "machine_ms")
	return AskDaemon[wire.DoctorResult](ctx, services, "doctor", params, &timeout)
}

// unreachedOrchd is the one check the CLI answers itself: whether it reached orchd, which runs every other.
func unreachedOrchd(err error) orchd.CheckFinding {
	return orchd.CheckFinding{Id: "orchd-reach", Label: "orchd reach", Status: "fail", Detail: "this CLI could not reach orchd: " + util.ErrorMessage(err)}
}

func currentProjectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return util.ProjectRoot(os.Getenv, cwd), nil
}

func runInteractiveDoctor(ctx context.Context, initial []orchd.CheckFinding, services types.DaemonClient) error {
	results := initial
	setup.RenderDoctorResults(results)
	fixable := []setup.FixableFinding{}
	for _, r := range results {
		if r.Fix != nil {
			fixable = append(fixable, setup.FixableFinding{ID: r.Id, Label: r.Label, Description: r.Fix.Description, Destructive: r.Fix.Destructive != nil && *r.Fix.Destructive})
		}
	}
	selected, err := setup.PickFixes(setup.DefaultPrompter, fixable)
	if err != nil {
		return err
	}
	// A nil selection is a cancelled menu; an empty one chose nothing.
	if selected == nil {
		return nil
	}
	if len(selected) > 0 {
		chosen := map[string]bool{}
		for _, id := range selected {
			chosen[id] = true
		}
		toApply := []string{}
		for _, r := range results {
			if r.Fix != nil && (r.Fix.Destructive == nil || !*r.Fix.Destructive) && chosen[r.Id] {
				toApply = append(toApply, r.Id)
			}
		}
		plural := "es"
		if len(toApply) == 1 {
			plural = ""
		}
		root, err := currentProjectRoot()
		if err != nil {
			return err
		}
		answer, err := setup.WithSpinner(fmt.Sprintf("Applying %d fix%s...", len(toApply), plural), "fixes applied", func() (wire.DoctorResult, error) {
			return AskDoctor(ctx, services, wire.DoctorParams{Fix: true, Only: toApply, Project: root})
		})
		if err != nil {
			return err
		}
		results = answer.Results
		setup.RenderDoctorResults(results)
	}
	failExit(results)
	return nil
}

// doctorReport is what `orch doctor --json` prints.
type doctorReport struct {
	Results []orchd.CheckFinding `json:"results"`
	Changes []string             `json:"changes"`
}

// CmdDoctor checks the install and, on request, fixes it.
func CmdDoctor(ctx context.Context, services types.DaemonClient, args []string) error {
	invocation, err := ParseCommand("doctor", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	if len(invocation.Positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	json := flags.Has("--json")
	yes := flags.Has("--yes")
	// A TTY session that did not demand json or an unattended -y apply gets the interactive fix menu
	// (bare `doctor` and `doctor --fix` both land here).
	interactive := !json && !yes && IsTerminal(os.Stdin)
	// Unattended: -y (or --fix with no TTY to prompt on) applies every fix, and every fix those uncover.
	fix := !interactive && (flags.Has("--fix") || yes)
	root, err := currentProjectRoot()
	if err != nil {
		return err
	}
	answer, err := AskDoctor(ctx, services, wire.DoctorParams{Fix: fix, Project: root})
	if err != nil {
		answer = wire.DoctorResult{Results: []orchd.CheckFinding{unreachedOrchd(err)}, Changes: []string{}}
	}
	if interactive {
		return runInteractiveDoctor(ctx, answer.Results, services)
	}
	results, changes := answer.Results, answer.Changes
	if json {
		if err := PrintJSON(doctorReport{Results: results, Changes: changes}, true); err != nil {
			return err
		}
	} else {
		rows := make([][]string, len(results))
		for i, r := range results {
			rows[i] = []string{strings.ToUpper(string(r.Status)), r.Label, r.Detail}
		}
		fmt.Print(table.RenderTable([]string{"STATUS", "CHECK", "DETAIL"}, rows, []int{8, 24}) + "\n")
		if len(changes) > 0 {
			lines := make([]string, len(changes))
			for i, c := range changes {
				lines[i] = "  - " + c
			}
			fmt.Print("Changes made:\n" + strings.Join(lines, "\n") + "\n")
		}
	}
	failExit(results)
	return nil
}
