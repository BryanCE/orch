package close

import (
	"context"
	"encoding/json"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// CloseTargetWire is one target orchd answers to close-targets.
type CloseTargetWire = orchd.CloseTarget

// TargetClosed is one target's close: whether it failed and why, and whether this close stopped it.
type TargetClosed struct {
	Failure *string
	Stopped bool
}

// CloseServices is what a close needs.
type CloseServices = types.DaemonClient

// closeOne ends one target where it runs, and records the ending: orchd signals its process and closes
// its pane there, through that host's orchd for one on a linked host. A refused close is this
// target's failure, not the sweep's.
func closeOne(ctx context.Context, services CloseServices, target CloseTargetWire) TargetClosed {
	timeoutMs, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		failure := util.ErrorMessage(err)
		return TargetClosed{Failure: &failure}
	}
	closed, err := commands.CallDaemon(ctx, services, wire.AgentClosedCall(wire.AgentClosedParams{Key: target.Key}), types.WriteGovernance{}, &timeoutMs)
	if err != nil {
		failure := util.ErrorMessage(err)
		return TargetClosed{Failure: &failure}
	}
	return TargetClosed{Stopped: closed.Outcome == "signalled"}
}

// CloseOutcome is one target's result from a multi-target close, with the reason it failed.
type CloseOutcome struct {
	Target string `json:"target"`
	// Handle is the diagnostic environment coordinate, nil when the pane interval is closed.
	Handle  *string `json:"handle"`
	Outcome string  `json:"outcome"`
	Error   *string `json:"error"`
}

// closeSweep is what closing every target did.
type closeSweep struct {
	results []CloseOutcome
	closed  []string
	ok      int
}

// closeEachTarget closes every target once, in order, recording an outcome for each.
//
// Multi-target commands record one outcome per target with the real error text.
// Prose on stderr is not something a caller
// can act on, and a payload carrying only the successes cannot tell a full
// sweep from a half one. A target named twice is closed once.
func closeEachTarget(ctx context.Context, services CloseServices, targets []CloseTargetWire, asJSON bool) closeSweep {
	logger := services.Logger
	sweep := closeSweep{results: []CloseOutcome{}, closed: []string{}}
	seen := map[string]struct{}{}
	for _, target := range targets {
		if _, done := seen[target.Key]; done {
			continue
		}
		seen[target.Key] = struct{}{}
		handle := target.Handle
		name := target.Name
		result := closeOne(ctx, services, target)
		if result.Failure != nil {
			logger.Error("close.failed", orchlog.Fields(map[string]any{"target": target.Key, "handle": handle, "error": *result.Failure}), nil)
			sweep.results = append(sweep.results, CloseOutcome{Target: target.Key, Handle: handle, Outcome: "error", Error: result.Failure})
			if !asJSON {
				fmt.Fprintf(commands.Stdout, "Could not close %s: %s\n", name, *result.Failure)
			}
			continue
		}
		sweep.closed = append(sweep.closed, target.Key)
		sweep.results = append(sweep.results, CloseOutcome{Target: target.Key, Handle: handle, Outcome: "done"})
		if !asJSON {
			ending := " (already stopped)."
			if result.Stopped {
				ending = "."
			}
			fmt.Fprintf(commands.Stdout, "Closed %s%s\n", name, ending)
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
func reportClose(ctx context.Context, services CloseServices, outcome closeSweep, flags closeFlags) error {
	requested := len(outcome.results)
	if flags.all && requested == 0 && !flags.json {
		fmt.Fprint(commands.Stdout, "No fleet agents to close.\n")
	}
	if flags.stream {
		// orchd knows every stream subscribed to it, and ends each one.
		answer, err := commands.ReadRpc(ctx, services, wire.EndStreamsCall(), nil)
		if err != nil {
			return err
		}
		if !flags.json {
			if answer.Ended != 0 {
				fmt.Fprintf(commands.Stdout, "Killed %v orch stream process(es).\n", answer.Ended)
			} else {
				fmt.Fprint(commands.Stdout, "No orch monitor or events stream running.\n")
			}
		}
	}
	if flags.json {
		fmt.Fprint(commands.Stdout, orchjson.Text(struct {
			Closed    []string       `json:"closed"`
			Results   []CloseOutcome `json:"results"`
			Requested int            `json:"requested"`
			OK        int            `json:"ok"`
			Stream    bool           `json:"stream"`
		}{outcome.closed, outcome.results, requested, outcome.ok, flags.stream}, false)+"\n")
	}
	// The exit code is set, never exited on: the JSON above is buffered, and exiting here
	// truncates the very payload a caller reads to find out WHICH target failed.
	if requested > 0 && outcome.ok != requested {
		commands.ExitCode = orchd.ExitCodeFailure
	}
	return nil
}

// CloseAgentQuietly closes one agent as another command's step: refused or failed ends that command.
func CloseAgentQuietly(ctx context.Context, services types.Services, target string) error {
	client := commands.DaemonClientOf(services)
	answer, err := commands.ReadRpc(ctx, client, wire.CloseTargetsCall(wire.CloseTargetsParams{Caller: commands.CallerParam(), Targets: []string{target}, All: false}), nil)
	if err != nil {
		return err
	}
	if answer.Refusal != nil {
		return refusal.Die(*answer.Refusal)
	}
	sweep := closeEachTarget(ctx, client, answer.Targets, true)
	if sweep.ok != len(sweep.results) {
		reasons := make([]string, len(sweep.results))
		for index, result := range sweep.results {
			if result.Error != nil {
				reasons[index] = *result.Error
			}
		}
		return refusal.Die(fmt.Sprintf("could not close %s: %s", target, strings.Join(reasons, "; ")))
	}
	return nil
}

// CmdClose is `orch close`.
func CmdClose(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("close", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	shape := closeFlags{all: flags.Has("--all"), stream: flags.Has("--stream"), json: flags.Has("--json")}
	if !shape.all && len(positional) == 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	client := commands.DaemonClientOf(services)
	answer, err := commands.ReadRpc(ctx, client, wire.CloseTargetsCall(wire.CloseTargetsParams{Caller: commands.CallerParam(), Targets: append([]string{}, positional...), All: shape.all}), nil)
	if err != nil {
		return err
	}
	if answer.Refusal != nil {
		return refusal.Die(*answer.Refusal)
	}
	return reportClose(ctx, client, closeEachTarget(ctx, client, answer.Targets, shape.json), shape)
}

// CmdAbort is `orch abort`.
func CmdAbort(ctx context.Context, services types.Services, args []string) error {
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
	resolved, err := commands.ResolveLifecycleArgument(ctx, client, invocation)
	if err != nil {
		return err
	}
	timeoutMs, err := verbs.HostCallTimeoutMs(client)
	if err != nil {
		return err
	}
	result, err := commands.CallDaemon(ctx, client, wire.AbortCall(wire.AbortParams{Target: resolved.Key}), types.WriteGovernance{}, &timeoutMs)
	if err != nil {
		return err
	}
	kind, err := result.Kind()
	if err != nil {
		return err
	}
	switch kind {
	case orchd.AbortedKindAnswer:
		answer, err := result.AsAnswer()
		if err != nil {
			return err
		}
		if asJSON {
			raw, err := json.Marshal(result)
			if err != nil {
				return err
			}
			fmt.Fprintf(commands.Stdout, "%s\n", raw)
		} else {
			fmt.Fprintf(commands.Stdout, "%s\n", answer.Text)
		}
		return nil
	case orchd.AbortedKindAborted:
		if asJSON {
			fmt.Fprint(commands.Stdout, orchjson.Text(struct {
				Target  string `json:"target"`
				Aborted bool   `json:"aborted"`
			}{resolved.Key, true}, false)+"\n")
		} else {
			fmt.Fprintf(commands.Stdout, "Aborted %s.\n", commands.LifecycleTargetName(resolved))
		}
	default:
		return fmt.Errorf("abort: unknown outcome kind %q", kind)
	}
	// The text is a message: the cancelled turn is gone, and this is what runs instead.
	if text != "" {
		message := []string{target, text}
		if asJSON {
			message = append(message, "--json")
		}
		return control.CmdMessage(ctx, client, message)
	}
	return nil
}
