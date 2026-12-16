package self

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// processOfCaller returns the caller's process as this host's OS sees it. A caller only ever dials its own host's
// orchd, so its pid is this host's and orchd reads the start token itself.
func processOfCaller(credential orchd.Caller) (orchd.HostedProcess, error) {
	token, ok := processidentity.OSProbe{}.StartToken(int(credential.Pid))
	var startToken orchd.Optional[string]
	if ok {
		startToken = orchd.Some(token)
	}
	return processidentity.HostedHere(credential.Pid, startToken)
}

// SelfIdentityOf returns the agent a credential names, resolved against the store. This is orchd's half of identity.
func SelfIdentityOf(ctx context.Context, s *store.Store, credential orchd.Caller) (*types.SelfIdentity, error) {
	if credential.Launch.Set {
		return &types.SelfIdentity{ID: credential.Launch.Value}, nil
	}
	if credential.Session != nil && credential.Session.SessionId.Set && credential.Session.SessionId.Value != "" {
		id, err := s.AgentIDBySessionToken(ctx, credential.Session.SessionId.Value)
		if err != nil || id == nil {
			return nil, err
		}
		return &types.SelfIdentity{ID: *id}, nil
	}
	process, err := processOfCaller(credential)
	if err != nil {
		return nil, err
	}
	id, err := s.AgentIDByProcess(ctx, process)
	if err != nil {
		return nil, err
	}
	if id == nil && credential.Session == nil {
		enclosing, err := EnclosingAgent(ctx, s, process)
		if err != nil || !enclosing.Set {
			return nil, err
		}
		return &types.SelfIdentity{ID: enclosing.Value}, nil
	}
	if id == nil {
		return nil, nil
	}
	return &types.SelfIdentity{ID: *id}, nil
}

// SpaceOfAgent returns the space one agent is composed into. A missing row is a real answer: an agent in no space is
// unscoped, and inventing a place for it is exactly what produced the fictional "local".
func SpaceOfAgent(ctx context.Context, s *store.Store, id string) (orchd.Optional[string], error) {
	environment, err := s.EnvironmentOf(ctx, id)
	if err != nil {
		return orchd.Optional[string]{}, nil
	}
	return environment.Space, nil
}

// CallerSpaceOf returns the space the credential's agent is composed into; nil for an unregistered caller.
func CallerSpaceOf(ctx context.Context, s *store.Store, credential orchd.Caller) (orchd.Optional[string], error) {
	identity, err := SelfIdentityOf(ctx, s, credential)
	if err != nil || identity == nil {
		return orchd.Optional[string]{}, err
	}
	return SpaceOfAgent(ctx, s, identity.ID)
}
