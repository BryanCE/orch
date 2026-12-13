package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PrintJSON writes one JSON value and a newline to stdout, with two-space indentation when indent is set
// and without escaping the characters JSON.stringify leaves alone.
func PrintJSON(value any, indent bool) error {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if indent {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(value); err != nil {
		return err
	}
	_, err := os.Stdout.Write(buffer.Bytes())
	return err
}

// LogFields turns alternating keys and values into the fields of one log record.
func LogFields(pairs ...any) map[string]types.LogValue {
	fields := make(map[string]types.LogValue, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		key, ok := pairs[i].(string)
		if !ok {
			continue
		}
		data, err := json.Marshal(pairs[i+1])
		if err != nil {
			continue
		}
		fields[key] = types.LogValue(data)
	}
	return fields
}

// worktreeLine is what orchd did with one orphan worktree, as a line.
func worktreeLine(worktree orchd.WorktreeCleaned) (string, error) {
	branch := "no branch"
	if worktree.Branch != nil {
		branch = *worktree.Branch
	}
	reason := ""
	if worktree.Reason != nil {
		reason = *worktree.Reason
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
func reportWorktrees(worktrees orchd.WorktreesCleaned, json bool) (int64, error) {
	if worktrees.Refused != nil {
		return 0, Die(*worktrees.Refused)
	}
	for _, worktree := range worktrees.Cleaned {
		if !json || string(worktree.Outcome) == "failed" {
			line, err := worktreeLine(worktree)
			if err != nil {
				return 0, err
			}
			fmt.Print(line)
		}
	}
	if len(worktrees.Cleaned) == 0 && !json {
		fmt.Print("No orphan worktrees to clean.\n")
	}
	return worktrees.Found, nil
}

// removeMalformedAgentDirs prints malformed presence directories reaped by orchd.
func removeMalformedAgentDirs(json bool, removed []string) []string {
	if !json {
		if len(removed) > 0 {
			fmt.Print("Removed malformed agent dirs:\n" + indentLines(removed) + "\n")
		} else {
			fmt.Print("No malformed agent dirs.\n")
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
func closeDeadAgentWrites(json bool, closed int64) int64 {
	if !json {
		if closed != 0 {
			fmt.Printf("Closed %d queued write(s) to dead agents.\n", closed)
		} else {
			fmt.Print("No queued writes to dead agents.\n")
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
func removeDeadAgentDirs(json bool, swept wire.CleanResult) []string {
	if !json {
		if len(swept.Reaped) > 0 {
			fmt.Print("Reaped dead agents:\n" + indentLines(swept.Reaped) + "\n")
		}
		if len(swept.Removed) > 0 {
			fmt.Print("Removed dead agent dirs:\n" + indentLines(swept.Removed) + "\n")
		}
		if len(swept.Reaped) == 0 && len(swept.Removed) == 0 {
			fmt.Print(nothingToReapMessage(swept.LiveHolders))
		}
	}
	return append([]string{}, swept.Removed...)
}

// cleanReport is what `orch clean --json` prints.
type cleanReport struct {
	Malformed []string `json:"malformed"`
	Closed    int64    `json:"closed"`
	Removed   []string `json:"removed"`
	Worktrees int64    `json:"worktrees"`
}

// CmdClean removes only what names no agent and closes writes nobody will read. Ended agents are
// history; --all is the one way to reap them.
func CmdClean(ctx context.Context, services types.DaemonClient, args []string) error {
	// A sweep reaps records and worktrees the caller does not own, which is destructive maintenance:
	// the user's or the pack orch's call, never a slave's. It refuses before reading anything, so
	// nothing is mutated.
	self, err := WhoAmI(ctx, services)
	if err != nil {
		return err
	}
	if self.Kind == "agent" {
		return Die("orch clean is operator-only: a spawned agent never reaps records it does not own. Ask the user or your orch to run it.")
	}
	invocation, err := ParseCommand("clean", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	if len(invocation.Positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	json := flags.Has("--json")
	all := flags.Has("--all")
	var worktreesIn any
	if flags.Has("--worktrees") {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		worktreesIn = cwd
	}
	swept, err := WriteRpc[wire.CleanResult](ctx, services, "clean", map[string]any{"all": all, "worktreesIn": worktreesIn}, types.WriteGovernance{}, 0)
	if err != nil {
		return err
	}
	malformed := removeMalformedAgentDirs(json, swept.Malformed)
	closed := closeDeadAgentWrites(json, swept.Closed)
	removed := []string{}
	if all {
		removed = removeDeadAgentDirs(json, swept)
	}
	var worktrees int64
	if swept.Worktrees != nil {
		worktrees, err = reportWorktrees(*swept.Worktrees, json)
		if err != nil {
			return err
		}
	}
	if json {
		return PrintJSON(cleanReport{Malformed: malformed, Closed: closed, Removed: removed, Worktrees: worktrees}, false)
	}
	return nil
}
