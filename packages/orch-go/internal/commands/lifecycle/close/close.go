package close

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// closeTargetWire is one target orchd answers to close-targets.
type closeTargetWire = orchd.CloseTarget

// targetClosed is one target's close: whether it failed and why, and whether this close stopped it.
type targetClosed struct {
	failure error
	stopped bool
}

// closeServices is what a close needs.
type closeServices = types.DaemonClient

// closeOne ends one target where it runs, and records the ending: orchd signals its process and closes
// its pane there, through that host's orchd for one on a linked host. A refused close is this
// target's failure, not the sweep's.
func closeOne(ctx context.Context, out *output.Output, services closeServices, target closeTargetWire) targetClosed {
	timeoutMs, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return targetClosed{failure: err}
	}
	closed, err := commands.CallDaemon(ctx, out, services, wire.AgentClosedCall(wire.AgentClosedParams{Key: target.Key}), types.WriteGovernance{}, &timeoutMs)
	if err != nil {
		return targetClosed{failure: err}
	}
	return targetClosed{stopped: closed.Outcome == "signalled"}
}

// closeOutcome is one target's result from a multi-target close, with the reason it failed.
type closeOutcome = orchd.CloseOutcome

// closeSweep is what closing every target did.
type closeSweep struct {
	results []closeOutcome
	closed  []string
	ok      int
}

// closeEachTarget closes every target once, in order, recording an outcome for each.
//
// Multi-target commands record one outcome per target with the real error text.
// Prose on stderr is not something a caller
// can act on, and a payload carrying only the successes cannot tell a full
// sweep from a half one. A target named twice is closed once.
func closeEachTarget(ctx context.Context, out *output.Output, services closeServices, targets []closeTargetWire, asJSON bool) closeSweep {
	logger := services.Logger
	sweep := closeSweep{results: []closeOutcome{}, closed: []string{}}
	seen := map[string]struct{}{}
	for _, target := range targets {
		if _, done := seen[target.Key]; done {
			continue
		}
		seen[target.Key] = struct{}{}
		handle := target.Handle
		name := target.Name
		result := closeOne(ctx, out, services, target)
		if result.failure != nil {
			failure := result.failure.Error()
			logger.Error("close.failed", orchlog.Text("target", target.Key), orchlog.TextOrNull("handle", handle), orchlog.Text("error", failure))
			sweep.results = append(sweep.results, closeOutcome{Target: target.Key, Handle: handle, Outcome: "error", Error: orchd.Some(failure)})
			if !asJSON {
				out.Print(fmt.Sprintf("Could not close %s: %s\n", name, failure))
			}
			continue
		}
		sweep.closed = append(sweep.closed, target.Key)
		sweep.results = append(sweep.results, closeOutcome{Target: target.Key, Handle: handle, Outcome: "done"})
		if !asJSON {
			ending := " (already stopped)."
			if result.stopped {
				ending = "."
			}
			out.Print(fmt.Sprintf("Closed %s%s\n", name, ending))
		}
	}
	sweep.ok = len(sweep.closed)
	return sweep
}

// closeFlags are the flags that shape what a close says.
type closeFlags struct {
	all    bool
	stream bool
	json   bool
}

// reportClose says what the whole close did, and sets the exit code from it.
func reportClose(ctx context.Context, out *output.Output, services closeServices, outcome closeSweep, flags closeFlags) error {
	requested := len(outcome.results)
	if flags.all && requested == 0 && !flags.json {
		out.Print("No fleet agents to close.\n")
	}
	if flags.stream {
		// orchd knows every stream subscribed to it, and ends each one.
		answer, err := commands.ReadRpc(ctx, out, services, wire.EndStreamsCall(), nil)
		if err != nil {
			return err
		}
		if !flags.json {
			if answer.Ended != 0 {
				out.Print(fmt.Sprintf("Killed %v orch stream process(es).\n", answer.Ended))
			} else {
				out.Print("No orch monitor or events stream running.\n")
			}
		}
	}
	if flags.json {
		out.Print(orchjson.Text(orchd.CloseOutput{
			Closed: outcome.closed, Results: outcome.results, Requested: float64(requested), Ok: float64(outcome.ok), Stream: flags.stream,
		}, false) + "\n")
	}
	// The exit code is set, never exited on: the JSON above is buffered, and exiting here
	// truncates the very payload a caller reads to find out WHICH target failed.
	if requested > 0 && outcome.ok != requested {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}

// CloseAgentQuietly closes one agent as another command's step: refused or failed ends that command.
func CloseAgentQuietly(ctx context.Context, out *output.Output, services types.Services, target string) error {
	client := commands.DaemonClientOf(services)
	answer, err := commands.ReadRpc(ctx, out, client, wire.CloseTargetsCall(wire.CloseTargetsParams{Caller: identity.CallerCredential(services.Getenv), Targets: []string{target}, All: false}), nil)
	if err != nil {
		return err
	}
	if answer.Refusal.Set {
		return refusal.Die(answer.Refusal.Value)
	}
	sweep := closeEachTarget(ctx, out, client, answer.Targets, true)
	if sweep.ok != len(sweep.results) {
		reasons := make([]string, len(sweep.results))
		for index, result := range sweep.results {
			if result.Error.Set {
				reasons[index] = result.Error.Value
			}
		}
		return refusal.Die(fmt.Sprintf("could not close %s: %s", target, strings.Join(reasons, "; ")))
	}
	return nil
}

// CmdClose is `orch close`.
func CmdClose(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("close", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	shape := closeFlags{all: flags.Has("--all"), stream: flags.Has("--stream"), json: flags.Has("--json")}
	if !shape.all && len(positional) == 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	client := commands.DaemonClientOf(services)
	answer, err := commands.ReadRpc(ctx, out, client, wire.CloseTargetsCall(wire.CloseTargetsParams{Caller: identity.CallerCredential(services.Getenv), Targets: append([]string{}, positional...), All: shape.all}), nil)
	if err != nil {
		return err
	}
	if answer.Refusal.Set {
		return refusal.Die(answer.Refusal.Value)
	}
	return reportClose(ctx, out, client, closeEachTarget(ctx, out, client, answer.Targets, shape.json), shape)
}

// CmdAbort is `orch abort`.
func CmdAbort(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, asJSON, err := commands.ParseCommandJson("abort", args)
	if err != nil {
		return err
	}
	positional := invocation.Positional
	target, err := commands.FirstPositional(invocation)
	if err != nil {
		return err
	}
	text := strings.Join(positional[1:], " ")
	client := commands.DaemonClientOf(services)
	// Abort itself has no close-authority gate. Lifecycle resolution still scopes a
	// driving session by its open lease; the operator remains unscoped.
	// orchd aborts it where it runs: here, or on its linked host over the link.
	resolved, err := commands.ResolveLifecycleArgument(ctx, out, client, invocation)
	if err != nil {
		return err
	}
	timeoutMs, err := verbs.HostCallTimeoutMs(client)
	if err != nil {
		return err
	}
	result, err := commands.CallDaemon(ctx, out, client, wire.AbortCall(wire.AbortParams{Target: resolved.Key}), types.WriteGovernance{}, &timeoutMs)
	if err != nil {
		return err
	}
	answered, err := printAbortOutcome(out, result, resolved, asJSON)
	if err != nil || answered {
		return err
	}
	// The text is a message: the cancelled turn is gone, and this is what runs instead.
	if text != "" {
		message := []string{target, text}
		if asJSON {
			message = append(message, "--json")
		}
		return control.CmdMessage(ctx, out, client, message)
	}
	return nil
}

// printAbortOutcome prints the daemon's abort outcome: the answer it returned, or the aborted target.
// answered reports that the outcome was an answer, which ends the abort without a follow-up message.
func printAbortOutcome(out *output.Output, result wire.AbortResult, resolved commands.ResolvedLifecycle, asJSON bool) (answered bool, err error) {
	variant, err := result.Variant()
	if err != nil {
		return false, err
	}
	switch outcome := variant.(type) {
	case orchd.AbortedAnswer:
		return true, printAbortAnswer(out, result, outcome, asJSON)
	case orchd.AbortedAborted:
		printAbortedTarget(out, resolved, asJSON)
	}
	return false, nil
}

// printAbortAnswer prints the abort answer, as JSON of the whole result when asJSON is set.
func printAbortAnswer(out *output.Output, result wire.AbortResult, answer orchd.AbortedAnswer, asJSON bool) error {
	if !asJSON {
		out.Print(fmt.Sprintf("%s\n", answer.Text))
		return nil
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	out.Print(fmt.Sprintf("%s\n", raw))
	return nil
}

// printAbortedTarget reports that the target was aborted, as JSON when asJSON is set.
func printAbortedTarget(out *output.Output, resolved commands.ResolvedLifecycle, asJSON bool) {
	if asJSON {
		out.Print(orchjson.Text(orchd.AbortOutput{Target: resolved.Key, Aborted: true}, false) + "\n")
		return
	}
	out.Print(fmt.Sprintf("Aborted %s.\n", commands.LifecycleTargetName(resolved)))
}
