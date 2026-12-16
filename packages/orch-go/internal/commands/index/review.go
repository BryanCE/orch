package index

import (
	"bufio"
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"io"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	lifeclose "github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reviewItem is one finished agent's branch waiting for review, read by the orchd of the host its worktree is on.
type reviewItem = orchd.ReviewItem

// cmdReview reviews finished worktree agents.
func cmdReview(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	return commands.RunSubcommand(ctx, services, "review", args, commands.Subcommands{
		"list": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return reviewList(ctx, out, services, invocation)
		},
		"approve": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return reviewApprove(ctx, out, services, invocation)
		},
		"reject": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			return reviewReject(ctx, out, services, invocation)
		},
		"review": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			if len(invocation.Positional) > 0 {
				return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
			}
			return reviewInteractive(ctx, out, services)
		},
	})
}

func reviewList(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	items, err := reviewItems(ctx, out, services)
	if err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(out, items, true)
	}
	if len(items) == 0 {
		out.Print("No worktree reviews pending.\n")
		return nil
	}
	rows := make([][]string, len(items))
	for i, item := range items {
		rows[i] = []string{item.Target, item.Branch, fmt.Sprint(item.CommitsAhead), item.Task, item.Summary}
	}
	out.Print(text.RenderTable([]string{"TARGET", "BRANCH", "AHEAD", "TASK", "SUMMARY"}, rows, []int{20, 24, 5, 40, 60}) + "\n")
	return nil
}

// reviewedItem is the one review target a subcommand names, or its usage line.
func reviewedItem(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) (reviewItem, error) {
	positional := invocation.Positional
	if len(positional) != 1 || positional[0] == "" {
		return reviewItem{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	items, err := reviewItems(ctx, out, services)
	if err != nil {
		return reviewItem{}, err
	}
	return findReviewItem(items, positional[0])
}

// landOf reads orchd's answer to land, which must be the land outcome.
func landOf(landed orchd.WorktreeActed) (orchd.WorktreeActedLand, error) {
	variant, err := landed.Variant()
	if err != nil {
		return orchd.WorktreeActedLand{}, err
	}
	switch land := variant.(type) {
	case orchd.WorktreeActedLand:
		return land, nil
	case orchd.WorktreeActedRemove, orchd.WorktreeActedReview:
	}
	return orchd.WorktreeActedLand{}, refusal.Die("orchd did not answer land with a land outcome: run it again.")
}

func reviewApprove(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	flags := invocation.Flags
	client := commands.DaemonClientOf(services)
	item, err := reviewedItem(ctx, out, services, invocation)
	if err != nil {
		return err
	}
	base := item.Base
	landed, err := commands.WriteRpc(ctx, out, client, wire.AgentWorktreeCall(wire.AgentWorktreeParams{Key: item.Key, Action: "land"}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	land, err := landOf(landed)
	if err != nil {
		return err
	}
	// The agent's directory is about to go: nothing it does after this lands anywhere.
	if !item.Ended {
		if err := lifeclose.CloseAgentQuietly(ctx, out, services, item.Key); err != nil {
			return err
		}
	}
	if _, err := commands.WriteRpc(ctx, out, client, wire.AgentWorktreeCall(wire.AgentWorktreeParams{Key: item.Key, Action: "remove"}), types.WriteGovernance{}, nil); err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(out, orchd.ReviewApproveOutput{Target: item.Target, Approved: orchd.ReviewApproveOutputApprovedTrue, Strategy: land.Strategy}, false)
	}
	out.Print(fmt.Sprintf("Approved %s: landed on %s (%s), closed the agent and removed the worktree.\n", item.Target, base, land.Strategy))
	return nil
}

// rejectedReport is what `orch review reject --json` prints.
type rejectedReport struct {
	Target   string `json:"target"`
	Rejected bool   `json:"rejected"`
}

func reviewReject(ctx context.Context, out *output.Output, services types.Services, invocation cli.Invocation) error {
	flags := invocation.Flags
	client := commands.DaemonClientOf(services)
	feedback, given := flags.Value("-m")
	if !given || feedback == "" {
		reason := "-m needs the feedback to send"
		return cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	fleet, err := commands.ReadFleet(ctx, out, client, false)
	if err != nil {
		return err
	}
	item, err := reviewedItem(ctx, out, services, invocation)
	if err != nil {
		return err
	}
	if item.Ended {
		return refusal.Die(fmt.Sprintf("Cannot reject %s: the agent has ended. Its branch %s is still there to land or clear.", item.Target, item.Branch))
	}
	if _, present := shared.IndexPresenceByID(fleet.Presence)[item.Key]; !present {
		return refusal.Die(fmt.Sprintf("Cannot reject %s: agent presence is missing.", item.Target))
	}
	if _, err := commands.WriteRpc(ctx, out, client, wire.MessageCall(wire.MessageParams{Target: item.Key, Text: feedback}), types.WriteGovernance{}, nil); err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(out, rejectedReport{Target: item.Target, Rejected: true}, false)
	}
	out.Print(fmt.Sprintf("Rejected %s; feedback re-dispatched in the same worktree.\n", item.Target))
	return nil
}

// question writes a prompt and reads one line the way a readline interface does.
func question(out *output.Output, reader *bufio.Reader, prompt string) (string, error) {
	out.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && !(err == io.EOF && line != "") {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// printReviewItem prints one review's target, branch, task, summary and diff.
func printReviewItem(out *output.Output, item reviewItem) {
	out.Print(fmt.Sprintf("\n=== %s: %s vs %s ===\n", item.Target, item.Branch, item.Base))
	if item.Task != "" {
		out.Print(fmt.Sprintf("Task: %s\n", item.Task))
	}
	if item.Summary != "" {
		out.Print(fmt.Sprintf("Summary: %s\n", item.Summary))
	}
	diff := item.Diff
	if diff == "" {
		diff = "(no diff)\n"
	}
	ending := "\n"
	if strings.HasSuffix(item.Diff, "\n") {
		ending = ""
	}
	out.Print("\n" + diff + ending)
}

// askReviewAction asks until the person answers approve, reject or skip, and returns that letter.
func askReviewAction(out *output.Output, reader *bufio.Reader) (string, error) {
	action := ""
	for action != "a" && action != "r" && action != "s" {
		answer, err := question(out, reader, "Action [a]pprove/[r]eject/[s]kip: ")
		if err != nil {
			return "", err
		}
		action = strings.ToLower(js.Trim(answer))
	}
	return action, nil
}

// askRejectFeedback asks until the person gives non-blank feedback, and returns it.
func askRejectFeedback(out *output.Output, reader *bufio.Reader) (string, error) {
	feedback := ""
	for js.Trim(feedback) == "" {
		var err error
		feedback, err = question(out, reader, "Feedback: ")
		if err != nil {
			return "", err
		}
	}
	return feedback, nil
}

func reviewInteractive(ctx context.Context, out *output.Output, services types.Services) error {
	items, err := reviewItems(ctx, out, services)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		out.Print("No worktree reviews pending.\n")
		return nil
	}
	reader := bufio.NewReader(os.Stdin)
	for _, item := range items {
		printReviewItem(out, item)
		action, err := askReviewAction(out, reader)
		if err != nil {
			return err
		}
		if action == "s" {
			continue
		}
		if action == "a" {
			if err := cmdReview(ctx, out, services, []string{"approve", item.Target}); err != nil {
				return err
			}
			continue
		}
		feedback, err := askRejectFeedback(out, reader)
		if err != nil {
			return err
		}
		if err := cmdReview(ctx, out, services, []string{"reject", item.Target, "-m", feedback}); err != nil {
			return err
		}
	}
	return nil
}

func reviewItems(ctx context.Context, out *output.Output, services types.Services) ([]reviewItem, error) {
	answer, err := commands.ReadRpc(ctx, out, commands.DaemonClientOf(services), wire.ReviewsCall(), nil)
	if err != nil {
		return nil, err
	}
	if answer.Reviews == nil {
		return []reviewItem{}, nil
	}
	return answer.Reviews, nil
}

func findReviewItem(items []reviewItem, target string) (reviewItem, error) {
	for _, candidate := range items {
		for _, name := range []string{candidate.Target, candidate.Key, candidate.Branch, candidate.Worktree} {
			if name == target {
				return candidate, nil
			}
		}
	}
	return reviewItem{}, refusal.Die(fmt.Sprintf("No reviewable worktree matches \"%s\". Run 'orch review list'.", target))
}
