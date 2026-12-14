// Package lifecycle holds the verbs that drive an agent's life: wait, reload, restart, rename, reset and close.
package lifecycle

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stateUntil is the wait that holds until an agent reports the status.
func stateUntil(status string) (orchd.WaitUntil, error) {
	var until orchd.WaitUntil
	err := until.FromWaitUntil0(orchd.WaitUntilState{Kind: orchd.State, Status: orchd.AgentState(status)})
	return until, err
}

// CmdWait is `orch wait`: block until one agent reaches a state.
func CmdWait(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("wait", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	status := "done"
	if value := flags.Value("--status"); value != nil {
		status = *value
	}
	if !agentstate.IsAgentState(status) {
		names := make([]string, len(agentstate.AgentStates))
		for i, state := range agentstate.AgentStates {
			names[i] = string(state)
		}
		reason := fmt.Sprintf("--status takes one of %s, not \"%s\"", strings.Join(names, ", "), status)
		return cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	timeout := float64(settings.Timeouts.WaitMS)
	if text := flags.Value("--timeout"); text != nil {
		timeout, err = cli.DurationSpan(*text, float64(time.Now().UnixMilli()))
		if err != nil {
			return err
		}
	}
	asJSON := flags.Has("--json")
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveLifecycleArgument(ctx, client, invocation)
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
	waited, err := commands.ReadRpc[wire.AgentWaitResult](ctx, client, "agent-wait", map[string]any{
		"caller": identity.CallerCredential(os.Getenv), "target": resolved.Key, "until": until, "timeoutMs": int64(timeout),
	}, &callTimeout)
	if err != nil {
		return err
	}
	if !waited.Reached {
		last := "unknown"
		if waited.State != nil {
			last = string(*waited.State)
		}
		return commands.Die(fmt.Sprintf("wait for %s %s \"%s\" timed out; its last state is %s.", name, util.ARROW, status, last))
	}
	if asJSON {
		commands.WriteStdout(orchjson.Text(struct {
			Target  string `json:"target"`
			Status  string `json:"status"`
			Reached bool   `json:"reached"`
		}{commands.PlaceLabel(resolved), status, true}, false) + "\n")
	} else {
		commands.WriteStdout(fmt.Sprintf("%s reached \"%s\".\n", name, status))
	}
	return nil
}

// OwnedAgentKeys is every orch-owned live agent, addressed by identity key. Keying on paneId instead
// silently skipped the entire detached fleet: a headless agent never has a pane.
func OwnedAgentKeys(ctx context.Context, services types.DaemonClient) ([]string, error) {
	// Ownership is the OPEN lease (Rule 11). A released one is history and must
	// stop answering here, or `--all` keeps messaging agents this orch let go.
	return commands.OwnedAgentKeys(ctx, services, false)
}

// LifecycleTargets is the targets a lifecycle command was given: the positionals, plus every agent
// this caller owns under `--all`, a right the caller must hold before the list is built.
func LifecycleTargets(ctx context.Context, services types.DaemonClient, self commands.CallerSelf, invocation cli.Invocation) ([]string, bool, error) {
	all := invocation.Flags.Has("--all")
	targets := append([]string{}, invocation.Positional...)
	if all {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return nil, false, err
		}
		if _, err := commands.RegisteredId(self); err != nil {
			return nil, false, err
		}
		keys, err := OwnedAgentKeys(ctx, services)
		if err != nil {
			return nil, false, err
		}
		targets = append(targets, keys...)
	}
	return targets, all, nil
}

// RequiredTargets is a drive verb's caller, its targets, and the flags every drive verb reads.
type RequiredTargets struct {
	Invocation cli.Invocation
	Self       commands.CallerSelf
	Targets    []string
	All        bool
	JSON       bool
	Steal      bool
	Selection  types.AgentFlags
}

// LifecycleCall parses a lifecycle call, resolves its caller and targets, and gathers its flags.
func LifecycleCall(ctx context.Context, services types.DaemonClient, verb string, args []string) (RequiredTargets, error) {
	invocation, err := commands.ParseCommand(verb, args)
	if err != nil {
		return RequiredTargets{}, err
	}
	self, err := commands.WhoAmI(ctx, services)
	if err != nil {
		return RequiredTargets{}, err
	}
	targets, all, err := LifecycleTargets(ctx, services, self, invocation)
	if err != nil {
		return RequiredTargets{}, err
	}
	if !all && len(targets) == 0 {
		return RequiredTargets{}, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	flags := invocation.Flags
	return RequiredTargets{
		Invocation: invocation, Self: self, Targets: targets, All: all,
		JSON: flags.Has("--json"), Steal: flags.Has("--steal"), Selection: commands.AgentFlags(flags),
	}, nil
}

// RequireLifecycleTargets is a drive verb's caller, its targets, and the flags every drive verb reads.
func RequireLifecycleTargets(ctx context.Context, services types.DaemonClient, verb string, args []string) (RequiredTargets, error) {
	required, err := LifecycleCall(ctx, services, verb, args)
	if err != nil {
		return RequiredTargets{}, err
	}
	if len(required.Targets) == 0 {
		return RequiredTargets{}, commands.Die(fmt.Sprintf("orch %s --all: you own no agents. Name the agent instead: orch %s <target>.", verb, verb))
	}
	return required, nil
}
