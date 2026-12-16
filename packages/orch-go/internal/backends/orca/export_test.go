package orca

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

var InputRetry = inputRetry
var CreateOrcaCli = createOrcaCli

var CreateOrcaHud = createOrcaHud

var FrameFor = frameFor

var CallerOrcaPaneKey = callerOrcaPaneKey
var OrcaBinary = orcaBinary

func (c *cli) Terminals(worktree orchd.Optional[string]) ([]orcaTerminal, error) {
	return c.terminals(worktree)
}

var NewOrcaCli = newOrcaCli

type OrcaBackend = orcaBackend

var OrcaBackendOf = orcaBackendOf

type OrcaHandle = orcaHandle

const OrcaPaneKey = orcaPaneKey

// SetCli replaces the backend's CLI.
func (b *orcaBackend) SetCli(c *cli) { b.cli = c }
