package orca

import (
	"context"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// OrcaPaneKey is the environment variable that identifies the caller's Orca pane.
const OrcaPaneKey = "ORCA_PANE_KEY"

// CallerOrcaPaneKey returns the caller's Orca pane key, if set and non-empty.
func CallerOrcaPaneKey(env shared.PlexerEnv) *string {
	key, ok := env[OrcaPaneKey]
	if !ok || key == "" {
		return nil
	}
	return &key
}

// CurrentOrcaTerminal finds the terminal identified by the caller's pane key.
func CurrentOrcaTerminal(cli OrcaCli, env shared.PlexerEnv) *OrcaTerminal {
	key := CallerOrcaPaneKey(env)
	if key == nil {
		return nil
	}
	terminals, err := cli.Terminals(nil)
	if err != nil {
		return nil
	}
	for _, row := range terminals {
		if row.TabID+":"+row.LeafID == *key {
			return &row
		}
	}
	return nil
}

// DetectOrca reports the Orca containing the caller, if any.
func DetectOrca(ctx context.Context, env shared.PlexerEnv, now func() time.Time, runner run.Runner) *types.DetectedPlexer {
	if CallerOrcaPaneKey(env) == nil {
		return nil
	}
	cli := CreateOrcaCli(ctx, runner, now)
	terminal := CurrentOrcaTerminal(cli, env)
	var handle *string
	if terminal != nil {
		handle = &terminal.Handle
	}
	return &types.DetectedPlexer{Plexer: "orca", Handle: handle, PlexerVersion: cli.Version()}
}
