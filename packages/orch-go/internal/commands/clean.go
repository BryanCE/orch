package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func parseNoPositionals(name string, args []string) (cli.Invocation, error) {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return cli.Invocation{}, err
	}
	if len(invocation.Positional) > 0 {
		return cli.Invocation{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return invocation, nil
}

// worktreeLine is what orchd did with one orphan worktree, as a line.
func worktreeLine(worktree orchd.WorktreeCleaned) (string, error) {
	branch := "no branch"
	if worktree.Branch.Set {
		branch = worktree.Branch.Value
	}
	reason := ""
	if worktree.Reason.Set {
		reason = worktree.Reason.Value
	}
	switch string(worktree.Outcome) {
	case "removed":
		return fmt.Sprintf("Removed orphan worktree %s (%s; empty or merged).\n", worktree.Path, branch), nil
	case "kept":
		return fmt.Sprintf("Kept orphan worktree %s (%s; %s). Re-run with --all to discard it.\n", worktree.Path, branch, reason), nil
	case "discarded":
		return fmt.Sprintf("Removed orphan worktree %s (%s); discarded %s.\n", worktree.Path, branch, reason), nil
	case "failed":
		return fmt.Sprintf("failed to clean worktree %s: %s\n", worktree.Path, reason), nil
	default:
		return "", fmt.Errorf("unknown worktree outcome %s", string(worktree.Outcome))
	}
}

// reportWorktrees prints the orphan worktrees orchd cleaned and returns how many orch made in the
// repository. A failure is printed even under --json, as it always was.
func reportWorktrees(out *output.Output, worktrees orchd.WorktreesCleaned, json bool) (int64, error) {
	variant, err := worktrees.Variant()
	if err != nil {
		return 0, err
	}
	switch outcome := variant.(type) {
	case orchd.WorktreesRefused:
		return 0, refusal.Die(outcome.Refused)
	case orchd.WorktreesCleanedDone:
		if err := printCleanedWorktrees(out, outcome, json); err != nil {
			return 0, err
		}
		return outcome.Found, nil
	}
	return 0, fmt.Errorf("unknown worktree cleanup outcome")
}

// printCleanedWorktrees prints each cleaned orphan worktree, or the empty notice when none was cleaned.
func printCleanedWorktrees(out *output.Output, cleaned orchd.WorktreesCleanedDone, json bool) error {
	for _, worktree := range cleaned.Cleaned {
		if !json || string(worktree.Outcome) == "failed" {
			line, err := worktreeLine(worktree)
			if err != nil {
				return err
			}
			out.Print(line)
		}
	}
	if len(cleaned.Cleaned) == 0 && !json {
		out.Print("No orphan worktrees to clean.\n")
	}
	return nil
}

// removeMalformedAgentDirs prints malformed presence directories reaped by orchd.
func removeMalformedAgentDirs(out *output.Output, json bool, removed []string) []string {
	if !json {
		if len(removed) > 0 {
			out.Print("Removed malformed agent dirs:\n" + indentLines(removed) + "\n")
		} else {
			out.Print("No malformed agent dirs.\n")
		}
	}
	return append([]string{}, removed...)
}

func indentLines(lines []string) string {
	indented := make([]string, len(lines))
	for i, line := range lines {
		indented[i] = "  " + line
	}
	return strings.Join(indented, "\n")
}

// closeDeadAgentWrites prints queued writes closed by orchd.
func closeDeadAgentWrites(out *output.Output, json bool, closed int64) int64 {
	if !json {
		if closed != 0 {
			out.Print(fmt.Sprintf("Closed %d queued write(s) to dead agents.\n", closed))
		} else {
			out.Print("No queued writes to dead agents.\n")
		}
	}
	return closed
}

// nothingToReapMessage explains why a --all sweep found no dead agents.
func nothingToReapMessage(liveHolders []string) string {
	if len(liveHolders) == 0 {
		return "Nothing to clean - no agent dirs exist.\n"
	}
	verb := "s are"
	if len(liveHolders) == 1 {
		verb = " is"
	}
	return fmt.Sprintf("Nothing to clean - %d agent%s live: %s. ", len(liveHolders), verb, strings.Join(liveHolders, ", ")) +
		"--all reaps DEAD agents only; close them first ('orch close --all'), then retry.\n"
}

// removeDeadAgentDirs prints the --all sweep performed by orchd.
func removeDeadAgentDirs(out *output.Output, json bool, swept wire.CleanResult) []string {
	if !json {
		if len(swept.Reaped) > 0 {
			out.Print("Reaped dead agents:\n" + indentLines(swept.Reaped) + "\n")
		}
		if len(swept.Removed) > 0 {
			out.Print("Removed dead agent dirs:\n" + indentLines(swept.Removed) + "\n")
		}
		if len(swept.Reaped) == 0 && len(swept.Removed) == 0 {
			out.Print(nothingToReapMessage(swept.LiveHolders))
		}
	}
	return append([]string{}, swept.Removed...)
}

// CmdClean removes only what names no agent and closes writes nobody will read. Ended agents are
// history; --all is the one way to reap them.
func CmdClean(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	// A sweep reaps records and worktrees the caller does not own, which is destructive maintenance:
	// the user's or the pack orch's call, never a slave's. It refuses before reading anything, so
	// nothing is mutated.
	self, err := WhoAmI(ctx, out, services)
	if err != nil {
		return err
	}
	if self.Kind == "agent" {
		return refusal.Die("orch clean is operator-only: a spawned agent never reaps records it does not own. Ask the user or your orch to run it.")
	}
	invocation, err := parseNoPositionals("clean", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	json := flags.Has("--json")
	all := flags.Has("--all")
	var worktreesIn orchd.Optional[string]
	if flags.Has("--worktrees") {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		worktreesIn = orchd.Some(cwd)
	}
	swept, err := WriteRpc(ctx, out, services, wire.CleanCall(wire.CleanParams{All: all, WorktreesIn: worktreesIn}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	malformed := removeMalformedAgentDirs(out, json, swept.Malformed)
	closed := closeDeadAgentWrites(out, json, int64(swept.Closed))
	removed := []string{}
	if all {
		removed = removeDeadAgentDirs(out, json, swept)
	}
	var worktrees int64
	if swept.Worktrees != nil {
		worktrees, err = reportWorktrees(out, *swept.Worktrees, json)
		if err != nil {
			return err
		}
	}
	if json {
		return PrintJSON(out, orchd.CleanOutput{Malformed: malformed, Closed: float64(closed), Removed: removed, Worktrees: float64(worktrees)}, false)
	}
	return nil
}

// PrintJSON writes one JSON value and a newline to stdout, indented by two spaces when indent is set.
func PrintJSON[T any](out *output.Output, value T, indent bool) error {
	text, err := orchjson.Stringify(value, indent)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, text+"\n")
	return err
}
