package orca

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// orcaPaneKey is the environment variable that identifies the caller's Orca pane.
const orcaPaneKey = "ORCA_PANE_KEY"

// callerOrcaPaneKey returns the caller's Orca pane key, if set and non-empty.
func callerOrcaPaneKey(env shared.PlexerEnv) orchd.Optional[string] {
	return orchd.NonEmpty(env[orcaPaneKey])
}

// currentOrcaTerminal finds the terminal identified by the caller's pane key.
func currentOrcaTerminal(cli *cli, env shared.PlexerEnv) *orcaTerminal {
	key := callerOrcaPaneKey(env)
	if !key.Set {
		return nil
	}
	terminals, err := cli.terminals(orchd.Optional[string]{})
	if err != nil {
		return nil
	}
	for _, row := range terminals {
		if string(row.TabID)+":"+string(row.LeafID) == key.Value {
			return &row
		}
	}
	return nil
}

// DetectOrca reports the Orca containing the caller, if any.
func DetectOrca(ctx context.Context, env shared.PlexerEnv, now func() time.Time, runner run.Runner, observe func(types.ToolExecRecord)) *types.DetectedPlexer {
	if !callerOrcaPaneKey(env).Set {
		return nil
	}
	cli := createOrcaCli(ctx, runner, now, observe)
	terminal := currentOrcaTerminal(cli, env)
	var handle orchd.Optional[string]
	if terminal != nil {
		handle = orchd.Some(terminal.Handle)
	}
	return &types.DetectedPlexer{Plexer: "orca", Handle: handle, PlexerVersion: cli.version()}
}
