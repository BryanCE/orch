package client

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PresenceSessionKind identifies the result of resolving the reporting session.
type PresenceSessionKind string

const (
	PresenceSessionKindNotOrch PresenceSessionKind = "not-orch"
	PresenceSessionKindOK      PresenceSessionKind = "ok"
)

// Valid reports whether a presence-session kind is declared.
func (kind PresenceSessionKind) Valid() bool {
	return kind == PresenceSessionKindNotOrch || kind == PresenceSessionKindOK
}

// PresenceSession is the reporting session's identity, orch root and settings, or that it is not orch.
type PresenceSession interface {
	Kind() PresenceSessionKind
}

// PresenceSessionNotOrch says that this session has nothing to report.
type PresenceSessionNotOrch struct{}

// Kind identifies a session with no orch launch credential or settings.
func (PresenceSessionNotOrch) Kind() PresenceSessionKind { return PresenceSessionKindNotOrch }

// PresenceSessionOK carries the reporting session's resolved identity, orch root and settings.
type PresenceSessionOK struct {
	Key      string             `json:"key"`
	OrchDir  types.OrchDir      `json:"orchDir"`
	Settings types.OrchSettings `json:"settings"`
}

// Kind identifies a reporting session with a launch credential and readable settings.
func (PresenceSessionOK) Kind() PresenceSessionKind { return PresenceSessionKindOK }

// PresenceSession resolves the reporting session's identity, orch root and settings. Only an agent orch spawned
// carries a launch credential; any other session has nothing to report.
func ResolvePresenceSession(getenv func(string) string) (PresenceSession, error) {
	key, err := launch.LaunchCredentialValue(getenv)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return PresenceSessionNotOrch{}, nil
	}
	orchDir := orchdir.EnvOrchDir(getenv)
	file, err := settings.ReadSettingsFile(settings.SettingsPath(string(orchDir)))
	if err != nil {
		return PresenceSessionNotOrch{}, nil
	}
	if file == nil {
		return PresenceSessionNotOrch{}, nil
	}
	values, err := settings.SettingsValues(file)
	if err != nil {
		return nil, fmt.Errorf("read reporting settings: %w", err)
	}
	return PresenceSessionOK{Key: *key, OrchDir: orchDir, Settings: values}, nil
}
