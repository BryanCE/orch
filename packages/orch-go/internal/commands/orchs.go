// Leading orchs reaching each other: `orch orchs` lists them, `orch message` talks to one.
package commands

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const noOrchs = "No leading orch you are paired with is live."

// pairDone is the past tense of a pair verb, and whether the verb is one.
func pairDone(verb string) (string, bool) {
	switch verb {
	case "pair":
		return "Paired", true
	case "unpair":
		return "Unpaired", true
	}
	return "", false
}

// ReadOrchs asks orchd for the leading orchs the caller may reach.
func ReadOrchs(ctx context.Context, out *output.Output, services types.Services) ([]orchd.PeerOrch, error) {
	answer, err := ReadRpc(ctx, out, DaemonClientOf(services), wire.OrchsCall(wire.OrchsParams{Caller: identity.CallerCredential(services.Getenv)}), nil)
	if err != nil {
		return nil, err
	}
	return answer.Orchs, nil
}

func orchRow(orch orchd.PeerOrch) []string {
	name := orch.Name
	if orch.Label.Set {
		name = orch.Name + " (" + orch.Label.Value + ")"
	}
	space := "-"
	if orch.Space.Set {
		space = orch.Space.Value
	}
	return []string{name, string(orch.Harness), space, string(orch.Host), orch.Project}
}

// changePair is `orch orchs pair|unpair <orch> <orch>`: the human names two leading orchs, and orchd records or ends their pair.
func changePair(ctx context.Context, out *output.Output, services types.Services, verb string, invocation cli.Invocation) error {
	if len(invocation.Positional) != 2 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	first, second := invocation.Positional[0], invocation.Positional[1]
	orchs, err := ReadOrchs(ctx, out, services)
	if err != nil {
		return err
	}
	one, err := onlyOrch(orchs, first)
	if err != nil {
		return err
	}
	other, err := onlyOrch(orchs, second)
	if err != nil {
		return err
	}
	orchsPair := []string{one.Id, other.Id}
	var call wire.Call[wire.OrchPairResult]
	switch verb {
	case "pair":
		call = wire.OrchPairCall(wire.OrchPairParams{Caller: identity.CallerCredential(services.Getenv), Orchs: orchsPair})
	case "unpair":
		call = wire.OrchUnpairCall(wire.OrchUnpairParams{Caller: identity.CallerCredential(services.Getenv), Orchs: orchsPair})
	default:
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	if _, err := ReadRpc(ctx, out, DaemonClientOf(services), call, nil); err != nil {
		return err
	}
	done, _ := pairDone(verb)
	out.Print(done + " " + one.Name + " and " + other.Name + ".\n")
	return nil
}

// CmdOrchs is `orch orchs`: list the leading orchs, or pair or unpair two of them.
func CmdOrchs(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := ParseCommand("orchs", args)
	if err != nil {
		return err
	}
	verb := invocation.Command.Name
	if _, isPair := pairDone(verb); isPair {
		return changePair(ctx, out, services, verb, invocation)
	}
	asJSON := invocation.Flags.Has("--json")
	orchs, err := ReadOrchs(ctx, out, services)
	if err != nil {
		return err
	}
	switch {
	case asJSON:
		if orchs == nil {
			orchs = []orchd.PeerOrch{}
		}
		out.Print(orchjson.Text(struct {
			Orchs []orchd.PeerOrch `json:"orchs"`
		}{orchs}, false) + "\n")
	case len(orchs) == 0:
		out.Print(noOrchs + "\n")
	default:
		rows := make([][]string, len(orchs))
		for i, orch := range orchs {
			rows[i] = orchRow(orch)
		}
		out.Print(text.RenderTable([]string{"NAME", "HARNESS", "SPACE", "HOST", "PROJECT"}, rows, nil) + "\n")
	}
	return nil
}

func namesOrch(orch orchd.PeerOrch, target string) bool {
	return orch.Id == target || orch.Name == target || (orch.Label.Set && orch.Label.Value == target)
}

func baseName(place string) string {
	if place == "" {
		return ""
	}
	return filepath.Base(place)
}

func worksIn(orch orchd.PeerOrch, target string) bool {
	resolved, err := filepath.Abs(target)
	if err != nil {
		resolved = target
	}
	return slices.ContainsFunc([]string{orch.Project, orch.Cwd}, func(place string) bool {
		return place == target || place == resolved || baseName(place) == target
	})
}

// MatchOrchs is the orchs a target names: by id, name or label first, else by the project or directory it works in.
func MatchOrchs(orchs []orchd.PeerOrch, target string) []orchd.PeerOrch {
	named := []orchd.PeerOrch{}
	for _, orch := range orchs {
		if namesOrch(orch, target) {
			named = append(named, orch)
		}
	}
	if len(named) > 0 {
		return named
	}
	working := []orchd.PeerOrch{}
	for _, orch := range orchs {
		if worksIn(orch, target) {
			working = append(working, orch)
		}
	}
	return working
}

func candidateLines(orchs []orchd.PeerOrch) string {
	lines := make([]string, len(orchs))
	for i, orch := range orchs {
		lines[i] = "  " + orch.Name + " in " + orch.Project
	}
	return strings.Join(lines, "\n")
}

func onlyOrch(orchs []orchd.PeerOrch, target string) (orchd.PeerOrch, error) {
	matches := MatchOrchs(orchs, target)
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return orchd.PeerOrch{}, refusal.Die(fmt.Sprintf("%s names several leading orchs. Name one:\n%s", target, candidateLines(matches)))
	}
	if len(orchs) == 0 {
		return orchd.PeerOrch{}, refusal.Die(noOrchs)
	}
	return orchd.PeerOrch{}, refusal.Die(fmt.Sprintf("No leading orch you may reach matches %s. Live orchs:\n%s", target, candidateLines(orchs)))
}
