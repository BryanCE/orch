// Leading orchs reaching each other: `orch orchs` lists them, `orch message` talks to one.
package commands

import (
	"context"
	"encoding/json"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/table"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var orchColumns = []string{"NAME", "HARNESS", "SPACE", "HOST", "PROJECT"}

const noOrchs = "No leading orch you are paired with is live."

var pairMethods = map[string]string{"pair": "orch-pair", "unpair": "orch-unpair"}
var pairDone = map[string]string{"pair": "Paired", "unpair": "Unpaired"}

// ReadOrchs asks orchd for the leading orchs the caller may reach.
func ReadOrchs(ctx context.Context, services types.Services) ([]orchd.PeerOrch, error) {
	answer, err := ReadRpc[wire.OrchsResult](ctx, DaemonClientOf(services), "orchs", map[string]any{"caller": identity.CallerCredential(os.Getenv)}, nil)
	if err != nil {
		return nil, err
	}
	return answer.Orchs, nil
}

func orchRow(orch orchd.PeerOrch) []string {
	name := orch.Name
	if orch.Label != nil {
		name = orch.Name + " (" + *orch.Label + ")"
	}
	space := "-"
	if orch.Space != nil {
		space = *orch.Space
	}
	return []string{name, string(orch.Harness), space, string(orch.Host), orch.Project}
}

// changePair is `orch orchs pair|unpair <orch> <orch>`: the human names two leading orchs, and orchd records or ends their pair.
func changePair(ctx context.Context, services types.Services, verb string, invocation cli.Invocation) error {
	if len(invocation.Positional) != 2 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	first, second := invocation.Positional[0], invocation.Positional[1]
	orchs, err := ReadOrchs(ctx, services)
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
	if _, err := ReadRpc[json.RawMessage](ctx, DaemonClientOf(services), pairMethods[verb], map[string]any{"caller": identity.CallerCredential(os.Getenv), "orchs": []string{one.Id, other.Id}}, nil); err != nil {
		return err
	}
	WriteStdout(pairDone[verb] + " " + one.Name + " and " + other.Name + ".\n")
	return nil
}

// CmdOrchs is `orch orchs`: list the leading orchs, or pair or unpair two of them.
func CmdOrchs(ctx context.Context, services types.Services, args []string) error {
	invocation, err := ParseCommand("orchs", args)
	if err != nil {
		return err
	}
	verb := invocation.Command.Name
	if _, ok := pairMethods[verb]; ok {
		return changePair(ctx, services, verb, invocation)
	}
	asJSON := invocation.Flags.Has("--json")
	orchs, err := ReadOrchs(ctx, services)
	if err != nil {
		return err
	}
	switch {
	case asJSON:
		if orchs == nil {
			orchs = []orchd.PeerOrch{}
		}
		WriteStdout(orchjson.Text(struct {
			Orchs []orchd.PeerOrch `json:"orchs"`
		}{orchs}, false) + "\n")
	case len(orchs) == 0:
		WriteStdout(noOrchs + "\n")
	default:
		rows := make([][]string, len(orchs))
		for i, orch := range orchs {
			rows[i] = orchRow(orch)
		}
		WriteStdout(table.RenderTable(orchColumns, rows, nil) + "\n")
	}
	return nil
}

func namesOrch(orch orchd.PeerOrch, target string) bool {
	return orch.Id == target || orch.Name == target || (orch.Label != nil && *orch.Label == target)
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
	for _, place := range []string{orch.Project, orch.Cwd} {
		if place == target || place == resolved || baseName(place) == target {
			return true
		}
	}
	return false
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
		return orchd.PeerOrch{}, Die(fmt.Sprintf("%s names several leading orchs. Name one:\n%s", target, candidateLines(matches)))
	}
	if len(orchs) == 0 {
		return orchd.PeerOrch{}, Die(noOrchs)
	}
	return orchd.PeerOrch{}, Die(fmt.Sprintf("No leading orch you may reach matches %s. Live orchs:\n%s", target, candidateLines(orchs)))
}
