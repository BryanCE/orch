package self

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// processOfCaller returns the caller's process as this host's OS sees it. A caller only ever dials its own host's
// orchd, so its pid is this host's and orchd reads the start token itself.
func processOfCaller(ctx context.Context, thisHost hosts.Here, credential orchd.Caller) (orchd.HostedProcess, error) {
	token, ok := processidentity.OSProbe{}.StartToken(ctx, int(credential.Pid))
	var startToken orchd.Optional[string]
	if ok {
		startToken = orchd.Some(token)
	}
	return processidentity.HostedHere(thisHost, credential.Pid, startToken)
}

// SelfIdentityOf returns the agent a credential names, resolved against the store. This is orchd's half of identity.
func SelfIdentityOf(ctx context.Context, thisHost hosts.Here, s *store.Store, credential orchd.Caller) (*types.SelfIdentity, error) {
	if credential.Launch.Set {
		return &types.SelfIdentity{ID: types.AgentId(credential.Launch.Value)}, nil
	}
	if token, ok := sessionTokenOf(credential); ok {
		id, err := s.AgentIDBySessionToken(ctx, token)
		return identityOf(id), err
	}
	return processIdentityOf(ctx, thisHost, s, credential)
}

// sessionTokenOf is the session token a credential carries, when it carries one that is not empty.
func sessionTokenOf(credential orchd.Caller) (string, bool) {
	if credential.Session == nil || !credential.Session.SessionId.Set {
		return "", false
	}
	token := credential.Session.SessionId.Value
	return token, token != ""
}

// identityOf is the identity of a found agent id, or nil when none was found.
func identityOf(id *string) *types.SelfIdentity {
	if id == nil {
		return nil
	}
	return &types.SelfIdentity{ID: types.AgentId(*id)}
}

// processIdentityOf names the agent a credential's process is. A caller with no session that is no
// agent itself is the agent that encloses its process.
func processIdentityOf(ctx context.Context, thisHost hosts.Here, s *store.Store, credential orchd.Caller) (*types.SelfIdentity, error) {
	process, err := processOfCaller(ctx, thisHost, credential)
	if err != nil {
		return nil, err
	}
	id, err := s.AgentIDByProcess(ctx, process)
	if err != nil {
		return nil, err
	}
	if id != nil || credential.Session != nil {
		return identityOf(id), nil
	}
	enclosing, err := EnclosingAgent(ctx, thisHost, s, process)
	if err != nil || !enclosing.Set {
		return nil, err
	}
	return &types.SelfIdentity{ID: types.AgentId(enclosing.Value)}, nil
}

// SpaceOfAgent returns the space one agent is composed into. A missing row is a real answer: an agent in no space is
// unscoped, and inventing a place for it is exactly what produced the fictional "local".
func SpaceOfAgent(ctx context.Context, s *store.Store, id string) (orchd.Optional[string], error) {
	environment, err := s.EnvironmentOf(ctx, types.AgentId(id))
	if err != nil {
		return orchd.Optional[string]{}, nil
	}
	return environment.Space, nil
}

// CallerSpaceOf returns the space the credential's agent is composed into; nil for an unregistered caller.
func CallerSpaceOf(ctx context.Context, thisHost hosts.Here, s *store.Store, credential orchd.Caller) (orchd.Optional[string], error) {
	identity, err := SelfIdentityOf(ctx, thisHost, s, credential)
	if err != nil || identity == nil {
		return orchd.Optional[string]{}, err
	}
	return SpaceOfAgent(ctx, s, string(identity.ID))
}
