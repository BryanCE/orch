package client

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// presenceSessionKind identifies the result of resolving the reporting session.
type presenceSessionKind string

const (
	PresenceSessionKindNotOrch presenceSessionKind = "not-orch"
	PresenceSessionKindOK      presenceSessionKind = "ok"
)

// Valid reports whether a presence-session kind is declared.
func (kind presenceSessionKind) Valid() bool {
	return kind == PresenceSessionKindNotOrch || kind == PresenceSessionKindOK
}

// PresenceSession is the reporting session's identity, orch root and settings, or that it is not orch.
type PresenceSession interface {
	Kind() presenceSessionKind
}

// presenceSessionNotOrch says that this session has nothing to report.
type presenceSessionNotOrch struct{}

// Kind identifies a session with no orch launch credential or settings.
func (presenceSessionNotOrch) Kind() presenceSessionKind { return PresenceSessionKindNotOrch }

// PresenceSessionOK carries the reporting session's resolved identity, orch root and settings.
type PresenceSessionOK struct {
	Key      string             `json:"key"`
	OrchDir  types.OrchDir      `json:"orchDir"`
	Settings types.OrchSettings `json:"settings"`
}

// Kind identifies a reporting session with a launch credential and readable settings.
func (PresenceSessionOK) Kind() presenceSessionKind { return PresenceSessionKindOK }

// PresenceSession resolves the reporting session's identity, orch root and settings. Only an agent orch spawned
// carries a launch credential; any other session has nothing to report.
func ResolvePresenceSession(reg *settings.Registry, getenv func(string) string) (PresenceSession, error) {
	key, err := launch.LaunchCredentialValue(getenv)
	if err != nil {
		return nil, err
	}
	if !key.Set {
		return presenceSessionNotOrch{}, nil
	}
	orchDir, err := orchdir.EnvOrchDir(getenv)
	if err != nil {
		return nil, err
	}
	values, err := settings.FileSettingsManager(reg, orchDir).CurrentOrNull()
	if err != nil {
		return nil, fmt.Errorf("read reporting settings: %w", err)
	}
	if values == nil {
		return presenceSessionNotOrch{}, nil
	}
	return PresenceSessionOK{Key: key.Value, OrchDir: orchDir, Settings: *values}, nil
}
