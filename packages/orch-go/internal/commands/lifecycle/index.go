// Package lifecycle holds the verbs that drive an agent's life: wait, reload, restart, rename, reset and close.
package lifecycle

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stateUntil is the wait that holds until an agent reports the status.
func stateUntil(status string) (orchd.WaitUntil, error) {
	return orchd.NewWaitUntilState(orchd.WaitUntilState{Kind: orchd.State, Status: orchd.AgentState(status)})
}

// readWaitStatus is the state `--status` names, "done" when the flag is absent.
func readWaitStatus(invocation cli.Invocation) (string, error) {
	status := "done"
	if named, given := invocation.Flags.Value("--status"); given {
		status = named
	}
	if orchd.AgentState(status).Valid() {
		return status, nil
	}
	agentStates := orchd.AgentStateValues
	names := make([]string, len(agentStates))
	for i, state := range agentStates {
		names[i] = string(state)
	}
	reason := fmt.Sprintf("--status takes one of %s, not \"%s\"", strings.Join(names, ", "), status)
	return "", cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
}

// readWaitTimeout is the wait in milliseconds: the --timeout span when given, else the setting.
func readWaitTimeout(services types.Services, invocation cli.Invocation) (float64, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return 0, err
	}
	timeout := float64(settings.Timeouts.WaitMS)
	if text, given := invocation.Flags.Value("--timeout"); given {
		timeout, err = cli.DurationSpan(text, types.Millis(services.Now()))
		if err != nil {
			return 0, err
		}
	}
	return timeout, nil
}

// CmdWait is `orch wait`: block until one agent reaches a state.
func CmdWait(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("wait", args)
	if err != nil {
		return err
	}
	status, err := readWaitStatus(invocation)
	if err != nil {
		return err
	}
	timeout, err := readWaitTimeout(services, invocation)
	if err != nil {
		return err
	}
	asJSON := invocation.Flags.Has("--json")
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveLifecycleArgument(ctx, out, client, invocation)
	if err != nil {
		return err
	}
	name := commands.LifecycleTargetName(resolved)
	// orchd waits on the state the agent reports, where it runs.
	hostTimeout, err := verbs.HostCallTimeoutMs(client)
	if err != nil {
		return err
	}
	callTimeout := int64(timeout) + hostTimeout
	until, err := stateUntil(status)
	if err != nil {
		return err
	}
	waited, err := commands.ReadRpc(ctx, out, client, wire.AgentWaitCall(wire.AgentWaitParams{Caller: identity.CallerCredential(services.Getenv), Target: resolved.Key, Until: until, TimeoutMs: int64(timeout)}), &callTimeout)
	if err != nil {
		return err
	}
	if !waited.Reached {
		last := "unknown"
		if waited.State.Set {
			last = string(waited.State.Value)
		}
		return refusal.Die(fmt.Sprintf("wait for %s %s \"%s\" timed out; its last state is %s.", name, util.ARROW, status, last))
	}
	if asJSON {
		out.Print(orchjson.Text(struct {
			Target  string `json:"target"`
			Status  string `json:"status"`
			Reached bool   `json:"reached"`
		}{commands.PlaceLabel(resolved), status, true}, false) + "\n")
	} else {
		out.Print(fmt.Sprintf("%s reached \"%s\".\n", name, status))
	}
	return nil
}

// ownedAgentKeys is every orch-owned live agent, addressed by identity key. Keying on paneId instead
// silently skipped the entire detached fleet: a headless agent never has a pane.
func ownedAgentKeys(ctx context.Context, out *output.Output, services types.DaemonClient) ([]string, error) {
	// Ownership is the OPEN lease (Rule 11). A released one is history and must
	// stop answering here, or `--all` keeps messaging agents this orch let go.
	return commands.OwnedAgentKeys(ctx, out, services, false)
}

// lifecycleTargets is the targets a lifecycle command was given: the positionals, plus every agent
// this caller owns under `--all`, a right the caller must hold before the list is built.
func lifecycleTargets(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, invocation cli.Invocation) ([]string, bool, error) {
	all := invocation.Flags.Has("--all")
	targets := append([]string{}, invocation.Positional...)
	if all {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return nil, false, err
		}
		if _, err := commands.RegisteredId(self); err != nil {
			return nil, false, err
		}
		keys, err := ownedAgentKeys(ctx, out, services)
		if err != nil {
			return nil, false, err
		}
		targets = append(targets, keys...)
	}
	return targets, all, nil
}

// requiredTargets is a drive verb's caller, its targets, and the flags every drive verb reads.
type requiredTargets struct {
	Invocation cli.Invocation
	self       commands.CallerSelf
	Targets    []string
	all        bool
	json       bool
	steal      bool
	selection  types.AgentFlags
}

// lifecycleCall parses a lifecycle call, resolves its caller and targets, and gathers its flags.
func lifecycleCall(ctx context.Context, out *output.Output, services types.DaemonClient, verb string, args []string) (requiredTargets, error) {
	invocation, err := commands.ParseCommand(verb, args)
	if err != nil {
		return requiredTargets{}, err
	}
	self, err := commands.WhoAmI(ctx, out, services)
	if err != nil {
		return requiredTargets{}, err
	}
	targets, all, err := lifecycleTargets(ctx, out, services, self, invocation)
	if err != nil {
		return requiredTargets{}, err
	}
	if !all && len(targets) == 0 {
		return requiredTargets{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	flags := invocation.Flags
	return requiredTargets{
		Invocation: invocation, self: self, Targets: targets, all: all,
		json: flags.Has("--json"), steal: flags.Has("--steal"), selection: commands.AgentFlags(flags),
	}, nil
}

// requireLifecycleTargets is a drive verb's caller, its targets, and the flags every drive verb reads.
func requireLifecycleTargets(ctx context.Context, out *output.Output, services types.DaemonClient, verb string, args []string) (requiredTargets, error) {
	required, err := lifecycleCall(ctx, out, services, verb, args)
	if err != nil {
		return requiredTargets{}, err
	}
	if len(required.Targets) == 0 {
		return requiredTargets{}, refusal.Die(fmt.Sprintf("orch %s --all: you own no agents. Name the agent instead: orch %s <target>.", verb, verb))
	}
	return required, nil
}
