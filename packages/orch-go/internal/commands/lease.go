package commands

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// oneTarget is the one target a lease verb names.
func oneTarget(invocation cli.Invocation) (string, error) {
	target, err := FirstPositional(invocation)
	if err != nil {
		return "", err
	}
	if len(invocation.Positional) != 1 {
		return "", usageError(invocation)
	}
	return target, nil
}

// CmdDetach releases the lease on one agent.
func CmdDetach(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("detach", args)
	if err != nil {
		return err
	}
	target, err := oneTarget(invocation)
	if err != nil {
		return err
	}
	jsonOut := invocation.Flags.Has("--json")
	actor, err := callerId(ctx, out, DaemonClientOf(services))
	if err != nil {
		return err
	}
	result, err := WriteRpc(ctx, out, DaemonClientOf(services), wire.DetachCall(wire.DetachParams{Target: target, Actor: actor}), types.WriteGovernance{Steal: invocation.Flags.Has("--steal")}, nil)
	if err != nil {
		return err
	}
	if jsonOut {
		return PrintJSON(out, orchd.LeaseReleaseOutput{Target: result.Id, Name: result.Name, Released: result.Released}, false)
	} else if result.Released {
		out.Print("Detached " + result.Name + ".\n")
	} else {
		out.Print(result.Name + ": no lease (already detached).\n")
	}
	return nil
}

// printOrphans handles bare `orch adopt`: the orphans the caller may name, and nothing taken.
func printOrphans(out *output.Output, agents []orchd.Orphan, jsonOut bool) error {
	if jsonOut {
		orphans := make([]orchd.OrphanOutput, len(agents))
		for i, agent := range agents {
			orphans[i] = orchd.OrphanOutput{Target: agent.Id, Name: agent.Name}
		}
		return PrintJSON(out, orchd.AdoptListOutput{Orphans: orphans}, false)
	} else if len(agents) == 0 {
		out.Print("No orphan agents.\n")
	} else {
		var listed strings.Builder
		for _, agent := range agents {
			listed.WriteString("  " + agent.Name + " (" + agent.Id + ")\n")
		}
		out.Print("Orphan agents, held by no live agent:\n" + listed.String() + "Adopt them by name: orch adopt <name>...\n")
	}
	return nil
}

// CmdAdopt takes orphan agents, or lists them when none is named.
func CmdAdopt(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, jsonOut, err := ParseCommandJson("adopt", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	all := flags.Has("--all")
	steal := flags.Has("--steal")
	if all && len(positional) > 0 {
		return usageError(invocation)
	}
	if err := checkAdoptSteal(steal, all, positional); err != nil {
		return err
	}
	client := DaemonClientOf(services)
	if !all && len(positional) == 0 {
		return listOrphans(ctx, out, client, jsonOut)
	}
	actor, err := callerId(ctx, out, client)
	if err != nil {
		return err
	}
	done, err := WriteRpc(ctx, out, client, wire.AdoptCall(adoptParams(actor, all, positional)), types.WriteGovernance{Steal: steal}, nil)
	if err != nil {
		return err
	}
	adopted := []orchd.OrphanOutput{}
	for _, result := range done.Results {
		if result.Adopted {
			adopted = append(adopted, orchd.OrphanOutput{Target: result.Id, Name: result.Name})
		}
	}
	return printAdopted(out, adopted, jsonOut)
}

// checkAdoptSteal refuses --steal unless it names exactly one agent.
func checkAdoptSteal(steal, all bool, positional []string) error {
	// C4: --steal takes ONE agent from ONE live orch, deliberately. A sweep that
	// silently took every live orch's fleet would be the opposite of deliberate.
	if steal && (all || len(positional) > 1) {
		return errors.New("orch adopt --steal takes one named agent from a live orch.")
	}
	return nil
}

// listOrphans prints the orphan agents that no live agent holds.
func listOrphans(ctx context.Context, out *output.Output, client types.DaemonClient, jsonOut bool) error {
	orphans, err := ReadRpc(ctx, out, client, wire.OrphansCall(wire.OrphansParams{}), nil)
	if err != nil {
		return err
	}
	return printOrphans(out, orphans.Agents, jsonOut)
}

// adoptParams builds the adopt request for every orphan, or for the named targets.
func adoptParams(actor string, all bool, positional []string) wire.AdoptParams {
	params := wire.AdoptParams{Actor: actor}
	if all {
		params.All = orchd.Some(all)
	} else {
		params.Targets = append([]string{}, positional...)
	}
	return params
}

// printAdopted prints the adopted agents, as JSON or as one line each.
func printAdopted(out *output.Output, adopted []orchd.OrphanOutput, jsonOut bool) error {
	if jsonOut {
		return PrintJSON(out, orchd.AdoptOutput{Adopted: adopted}, false)
	}
	if len(adopted) == 0 {
		out.Print("No orphan agents to adopt.\n")
		return nil
	}
	for _, result := range adopted {
		out.Print("Adopted " + result.Name + ".\n")
	}
	return nil
}

// reapHint is the line under a reap candidate in the picker.
func reapHint(candidate orchd.ReapCandidate) string {
	ownership := "unleased"
	if variant, err := candidate.Ownership.Variant(); err == nil {
		switch owner := variant.(type) {
		case orchd.ReapOwnershipLeased:
			ownership = "leased by " + owner.Holder
		case orchd.ReapOwnershipUnleased:
			if owner.Reason == orchd.ReapOwnershipUnleasedReasonHolderGone {
				ownership = "holder gone"
			}
		}
	}
	process := "process gone"
	if candidate.ProcessLive {
		process = "process live"
	}
	created := format.FormatTimestamp(float64(candidate.CreatedAt), "minute")
	return ownership + " - " + process + " - " + created
}

func printReaped(out *output.Output, reaped []orchd.LeaseResult) {
	if len(reaped) == 0 {
		out.Print("Nothing reaped.\n")
		return
	}
	for _, result := range reaped {
		out.Print("Reaped " + result.Name + ".\n")
	}
}

func reapOne(ctx context.Context, out *output.Output, client types.DaemonClient, target, actor string) ([]orchd.LeaseResult, error) {
	params := wire.ReapParams{Target: target}
	if actor != "" {
		params.Actor = actor
	}
	result, err := WriteRpc(ctx, out, client, wire.ReapCall(params), types.WriteGovernance{}, nil)
	if err != nil {
		return nil, err
	}
	return result.Reaped, nil
}

func reapInteractive(ctx context.Context, out *output.Output, services types.Services, actor string, prompter setup.Prompter) error {
	client := DaemonClientOf(services)
	listed, err := WriteRpc(ctx, out, client, wire.ReapCandidatesCall(wire.ReapCandidatesParams{Actor: actor}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	options := make([]setup.PromptOption, len(listed.Candidates))
	for i, candidate := range listed.Candidates {
		hint := reapHint(candidate)
		checked := string(candidate.Classification) == "dead"
		options[i] = setup.PromptOption{Value: candidate.Id, Label: candidate.Name + " (" + candidate.HarnessId + ")", Hint: orchd.Some(hint), Checked: orchd.Some(checked)}
	}
	selected, err := setup.PromptMultiselect(ctx, prompter, "Select agents to reap", options)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}
	reaped := []orchd.LeaseResult{}
	for _, target := range selected {
		one, err := reapOne(ctx, out, client, target, actor)
		if err != nil {
			return err
		}
		reaped = append(reaped, one...)
	}
	printReaped(out, reaped)
	return nil
}

// CmdReap reaps agents orchd names, or picks them on a terminal.
func CmdReap(ctx context.Context, out *output.Output, services types.Services, args []string, prompter setup.Prompter) error {
	invocation, err := ParseCommand("reap", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	jsonOut := flags.Has("--json")
	client := DaemonClientOf(services)
	if flags.Has("--dead") {
		if len(positional) > 0 {
			return usageError(invocation)
		}
		return reapDeadAgents(ctx, out, client, jsonOut)
	}

	if len(positional) == 0 {
		if !util.IsTerminal(os.Stdin) {
			return usageError(invocation)
		}
		actor, err := callerId(ctx, out, client)
		if err != nil {
			return err
		}
		return reapInteractive(ctx, out, services, actor, prompter)
	}

	target, err := oneTarget(invocation)
	if err != nil {
		return err
	}
	reaped, err := reapOne(ctx, out, client, target, "")
	if err != nil {
		return err
	}
	result := reaped[0]
	if jsonOut {
		return PrintJSON(out, orchd.ReapOutput{Target: result.Id, Name: result.Name, Reaped: true}, false)
	} else {
		out.Print("Reaped " + result.Name + ".\n")
	}
	return nil
}

// reapDeadAgents reaps every dead agent orchd names and prints the result.
func reapDeadAgents(ctx context.Context, out *output.Output, client types.DaemonClient, jsonOut bool) error {
	actor, err := callerId(ctx, out, client)
	if err != nil {
		return err
	}
	dead := true
	done, err := WriteRpc(ctx, out, client, wire.ReapCall(wire.ReapParams{Dead: orchd.Some(dead), Actor: actor}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	if jsonOut {
		rows := make([]orchd.ReapDeadAgentOutput, len(done.Reaped))
		for i, result := range done.Reaped {
			rows[i] = orchd.ReapDeadAgentOutput{Target: result.Id, Name: result.Name}
		}
		return PrintJSON(out, orchd.ReapDeadOutput(rows), false)
	}
	printReaped(out, done.Reaped)
	return nil
}
