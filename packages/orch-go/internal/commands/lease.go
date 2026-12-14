package commands

import (
	"context"
	"errors"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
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
func CmdDetach(ctx context.Context, services types.Services, args []string) error {
	invocation, err := ParseCommand("detach", args)
	if err != nil {
		return err
	}
	target, err := oneTarget(invocation)
	if err != nil {
		return err
	}
	jsonOut := invocation.Flags.Has("--json")
	actor, err := CallerId(ctx, DaemonClientOf(services))
	if err != nil {
		return err
	}
	result, err := WriteRpc[wire.DetachResult](ctx, DaemonClientOf(services), "detach", map[string]any{"target": target, "actor": actor}, types.WriteGovernance{Steal: invocation.Flags.Has("--steal")}, nil)
	if err != nil {
		return err
	}
	if jsonOut {
		writeText(orchjson.Text(struct {
			Target   string `json:"target"`
			Name     string `json:"name"`
			Released bool   `json:"released"`
		}{result.Id, result.Name, result.Released}, false) + "\n")
	} else if result.Released {
		writeText("Detached " + result.Name + ".\n")
	} else {
		writeText(result.Name + ": no lease (already detached).\n")
	}
	return nil
}

// printOrphans handles bare `orch adopt`: the orphans the caller may name, and nothing taken.
func printOrphans(agents []orchd.Orphan, jsonOut bool) {
	type orphan struct {
		Target string `json:"target"`
		Name   string `json:"name"`
	}
	if jsonOut {
		orphans := make([]orphan, len(agents))
		for i, agent := range agents {
			orphans[i] = orphan{agent.Id, agent.Name}
		}
		writeText(orchjson.Text(struct {
			Orphans []orphan `json:"orphans"`
		}{orphans}, false) + "\n")
	} else if len(agents) == 0 {
		writeText("No orphan agents.\n")
	} else {
		var listed strings.Builder
		for _, agent := range agents {
			listed.WriteString("  " + agent.Name + " (" + agent.Id + ")\n")
		}
		writeText("Orphan agents, held by no live agent:\n" + listed.String() + "Adopt them by name: orch adopt <name>...\n")
	}
}

// CmdAdopt takes orphan agents, or lists them when none is named.
func CmdAdopt(ctx context.Context, services types.Services, args []string) error {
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
	// C4: --steal takes ONE agent from ONE live orch, deliberately. A sweep that
	// silently took every live orch's fleet would be the opposite of deliberate.
	if steal && (all || len(positional) > 1) {
		return errors.New("orch adopt --steal takes one named agent from a live orch.")
	}
	client := DaemonClientOf(services)
	if !all && len(positional) == 0 {
		orphans, err := ReadRpc[wire.OrphansResult](ctx, client, "orphans", map[string]any{}, nil)
		if err != nil {
			return err
		}
		printOrphans(orphans.Agents, jsonOut)
		return nil
	}
	actor, err := CallerId(ctx, client)
	if err != nil {
		return err
	}
	params := map[string]any{"targets": append([]string{}, positional...), "actor": actor}
	if all {
		params = map[string]any{"all": true, "actor": actor}
	}
	done, err := WriteRpc[wire.AdoptResult](ctx, client, "adopt", params, types.WriteGovernance{Steal: steal}, nil)
	if err != nil {
		return err
	}
	type adoptedRow struct {
		Target string `json:"target"`
		Name   string `json:"name"`
	}
	adopted := []adoptedRow{}
	for _, result := range done.Results {
		if result.Adopted {
			adopted = append(adopted, adoptedRow{result.Id, result.Name})
		}
	}
	if jsonOut {
		writeText(orchjson.Text(struct {
			Adopted []adoptedRow `json:"adopted"`
		}{adopted}, false) + "\n")
	} else if len(adopted) == 0 {
		writeText("No orphan agents to adopt.\n")
	} else {
		for _, result := range adopted {
			writeText("Adopted " + result.Name + ".\n")
		}
	}
	return nil
}

// reapHint is the line under a reap candidate in the picker.
func reapHint(candidate orchd.ReapCandidate) string {
	ownership := "unleased"
	if leased, err := candidate.Ownership.AsReapCandidateOwnership0(); err == nil && string(leased.Kind) == "leased" {
		ownership = "leased by " + leased.Holder
	} else if unleased, err := candidate.Ownership.AsReapCandidateOwnership1(); err == nil && string(unleased.Reason) == "holder-gone" {
		ownership = "holder gone"
	}
	process := "process gone"
	if candidate.ProcessLive {
		process = "process live"
	}
	created := format.FormatTimestamp(float64(candidate.CreatedAt), "minute")
	return ownership + " - " + process + " - " + created
}

func printReaped(reaped []orchd.LeaseResult) {
	if len(reaped) == 0 {
		writeText("Nothing reaped.\n")
		return
	}
	for _, result := range reaped {
		writeText("Reaped " + result.Name + ".\n")
	}
}

func reapOne(ctx context.Context, client types.DaemonClient, target, actor string) ([]orchd.LeaseResult, error) {
	params := map[string]any{"target": target}
	if actor != "" {
		params["actor"] = actor
	}
	result, err := WriteRpc[wire.ReapResult](ctx, client, "reap", params, types.WriteGovernance{}, nil)
	if err != nil {
		return nil, err
	}
	return result.Reaped, nil
}

func reapInteractive(ctx context.Context, services types.Services, actor string, prompter setup.Prompter) error {
	client := DaemonClientOf(services)
	listed, err := WriteRpc[wire.ReapCandidatesResult](ctx, client, "reap-candidates", map[string]any{"actor": actor}, types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	options := make([]setup.PromptOption, len(listed.Candidates))
	for i, candidate := range listed.Candidates {
		hint := reapHint(candidate)
		checked := string(candidate.Classification) == "dead"
		options[i] = setup.PromptOption{Value: candidate.Id, Label: candidate.Name + " (" + candidate.HarnessId + ")", Hint: &hint, Checked: &checked}
	}
	selected, err := setup.PromptMultiselect(prompter, "Select agents to reap", options)
	if err != nil {
		return err
	}
	if selected == nil {
		return nil
	}
	reaped := []orchd.LeaseResult{}
	for _, target := range selected {
		one, err := reapOne(ctx, client, target, actor)
		if err != nil {
			return err
		}
		reaped = append(reaped, one...)
	}
	printReaped(reaped)
	return nil
}

// stdinIsTTY reports whether standard input is a terminal.
func stdinIsTTY() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// CmdReap reaps agents orchd names, or picks them on a terminal.
func CmdReap(ctx context.Context, services types.Services, args []string, prompter setup.Prompter) error {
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
		actor, err := CallerId(ctx, client)
		if err != nil {
			return err
		}
		done, err := WriteRpc[wire.ReapResult](ctx, client, "reap", map[string]any{"dead": true, "actor": actor}, types.WriteGovernance{}, nil)
		if err != nil {
			return err
		}
		if jsonOut {
			type reapedRow struct {
				Target string `json:"target"`
				Name   string `json:"name"`
			}
			rows := make([]reapedRow, len(done.Reaped))
			for i, result := range done.Reaped {
				rows[i] = reapedRow{result.Id, result.Name}
			}
			writeText(orchjson.Text(rows, false) + "\n")
		} else {
			printReaped(done.Reaped)
		}
		return nil
	}

	if len(positional) == 0 {
		if !stdinIsTTY() {
			return usageError(invocation)
		}
		actor, err := CallerId(ctx, client)
		if err != nil {
			return err
		}
		return reapInteractive(ctx, services, actor, prompter)
	}

	target, err := oneTarget(invocation)
	if err != nil {
		return err
	}
	reaped, err := reapOne(ctx, client, target, "")
	if err != nil {
		return err
	}
	result := reaped[0]
	if jsonOut {
		writeText(orchjson.Text(struct {
			Target string `json:"target"`
			Name   string `json:"name"`
			Reaped bool   `json:"reaped"`
		}{result.Id, result.Name, true}, false) + "\n")
	} else {
		writeText("Reaped " + result.Name + ".\n")
	}
	return nil
}
