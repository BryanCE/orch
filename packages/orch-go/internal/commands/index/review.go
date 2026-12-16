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
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reviewItem is one finished agent's branch waiting for review, read by the orchd of the host its worktree is on.
type reviewItem = orchd.ReviewItem

// cmdReview reviews finished worktree agents.
func cmdReview(ctx context.Context, services types.Services, args []string) error {
	return commands.RunSubcommand(ctx, services, "review", args, commands.Subcommands{
		"list":    reviewList,
		"approve": reviewApprove,
		"reject":  reviewReject,
		"review": func(ctx context.Context, services types.Services, invocation cli.Invocation) error {
			if len(invocation.Positional) > 0 {
				return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
			}
			return reviewInteractive(ctx, services)
		},
	})
}

func reviewList(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	items, err := reviewItems(ctx, services)
	if err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(items, true)
	}
	if len(items) == 0 {
		commands.Stdout.Print("No worktree reviews pending.\n")
		return nil
	}
	rows := make([][]string, len(items))
	for i, item := range items {
		rows[i] = []string{item.Target, item.Branch, fmt.Sprint(item.CommitsAhead), item.Task, item.Summary}
	}
	commands.Stdout.Print(text.RenderTable([]string{"TARGET", "BRANCH", "AHEAD", "TASK", "SUMMARY"}, rows, []int{20, 24, 5, 40, 60}) + "\n")
	return nil
}

// reviewedItem is the one review target a subcommand names, or its usage line.
func reviewedItem(ctx context.Context, services types.Services, invocation cli.Invocation) (reviewItem, error) {
	positional := invocation.Positional
	if len(positional) != 1 || positional[0] == "" {
		return reviewItem{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	items, err := reviewItems(ctx, services)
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

func reviewApprove(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	flags := invocation.Flags
	client := commands.DaemonClientOf(services)
	item, err := reviewedItem(ctx, services, invocation)
	if err != nil {
		return err
	}
	base := item.Base
	landed, err := commands.WriteRpc(ctx, client, wire.AgentWorktreeCall(wire.AgentWorktreeParams{Key: item.Key, Action: "land"}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	land, err := landOf(landed)
	if err != nil {
		return err
	}
	// The agent's directory is about to go: nothing it does after this lands anywhere.
	if !item.Ended {
		if err := lifeclose.CloseAgentQuietly(ctx, services, item.Key); err != nil {
			return err
		}
	}
	if _, err := commands.WriteRpc(ctx, client, wire.AgentWorktreeCall(wire.AgentWorktreeParams{Key: item.Key, Action: "remove"}), types.WriteGovernance{}, nil); err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(orchd.ReviewApproveOutput{Target: item.Target, Approved: orchd.ReviewApproveOutputApprovedTrue, Strategy: land.Strategy}, false)
	}
	commands.Stdout.Print(fmt.Sprintf("Approved %s: landed on %s (%s), closed the agent and removed the worktree.\n", item.Target, base, land.Strategy))
	return nil
}

// rejectedReport is what `orch review reject --json` prints.
type rejectedReport struct {
	Target   string `json:"target"`
	Rejected bool   `json:"rejected"`
}

func reviewReject(ctx context.Context, services types.Services, invocation cli.Invocation) error {
	flags := invocation.Flags
	client := commands.DaemonClientOf(services)
	feedback, given := flags.Value("-m")
	if !given || feedback == "" {
		reason := "-m needs the feedback to send"
		return cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	fleet, err := commands.ReadFleet(ctx, client, false)
	if err != nil {
		return err
	}
	item, err := reviewedItem(ctx, services, invocation)
	if err != nil {
		return err
	}
	if item.Ended {
		return refusal.Die(fmt.Sprintf("Cannot reject %s: the agent has ended. Its branch %s is still there to land or clear.", item.Target, item.Branch))
	}
	if _, present := shared.IndexPresenceByID(fleet.Presence)[item.Key]; !present {
		return refusal.Die(fmt.Sprintf("Cannot reject %s: agent presence is missing.", item.Target))
	}
	if _, err := commands.WriteRpc(ctx, client, wire.MessageCall(wire.MessageParams{Target: item.Key, Text: feedback}), types.WriteGovernance{}, nil); err != nil {
		return err
	}
	if flags.Has("--json") {
		return commands.PrintJSON(rejectedReport{Target: item.Target, Rejected: true}, false)
	}
	commands.Stdout.Print(fmt.Sprintf("Rejected %s; feedback re-dispatched in the same worktree.\n", item.Target))
	return nil
}

// question writes a prompt and reads one line the way a readline interface does.
func question(reader *bufio.Reader, prompt string) (string, error) {
	commands.Stdout.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && !(err == io.EOF && line != "") {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// printReviewItem prints one review's target, branch, task, summary and diff.
func printReviewItem(item reviewItem) {
	commands.Stdout.Print(fmt.Sprintf("\n=== %s: %s vs %s ===\n", item.Target, item.Branch, item.Base))
	if item.Task != "" {
		commands.Stdout.Print(fmt.Sprintf("Task: %s\n", item.Task))
	}
	if item.Summary != "" {
		commands.Stdout.Print(fmt.Sprintf("Summary: %s\n", item.Summary))
	}
	diff := item.Diff
	if diff == "" {
		diff = "(no diff)\n"
	}
	ending := "\n"
	if strings.HasSuffix(item.Diff, "\n") {
		ending = ""
	}
	commands.Stdout.Print("\n" + diff + ending)
}

// askReviewAction asks until the person answers approve, reject or skip, and returns that letter.
func askReviewAction(reader *bufio.Reader) (string, error) {
	action := ""
	for action != "a" && action != "r" && action != "s" {
		answer, err := question(reader, "Action [a]pprove/[r]eject/[s]kip: ")
		if err != nil {
			return "", err
		}
		action = strings.ToLower(js.Trim(answer))
	}
	return action, nil
}

// askRejectFeedback asks until the person gives non-blank feedback, and returns it.
func askRejectFeedback(reader *bufio.Reader) (string, error) {
	feedback := ""
	for js.Trim(feedback) == "" {
		var err error
		feedback, err = question(reader, "Feedback: ")
		if err != nil {
			return "", err
		}
	}
	return feedback, nil
}

func reviewInteractive(ctx context.Context, services types.Services) error {
	items, err := reviewItems(ctx, services)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		commands.Stdout.Print("No worktree reviews pending.\n")
		return nil
	}
	reader := bufio.NewReader(os.Stdin)
	for _, item := range items {
		printReviewItem(item)
		action, err := askReviewAction(reader)
		if err != nil {
			return err
		}
		if action == "s" {
			continue
		}
		if action == "a" {
			if err := cmdReview(ctx, services, []string{"approve", item.Target}); err != nil {
				return err
			}
			continue
		}
		feedback, err := askRejectFeedback(reader)
		if err != nil {
			return err
		}
		if err := cmdReview(ctx, services, []string{"reject", item.Target, "-m", feedback}); err != nil {
			return err
		}
	}
	return nil
}

func reviewItems(ctx context.Context, services types.Services) ([]reviewItem, error) {
	answer, err := commands.ReadRpc(ctx, commands.DaemonClientOf(services), wire.ReviewsCall(), nil)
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
