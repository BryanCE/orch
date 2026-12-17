package authority

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CallerKindOf classifies the caller from its harness marker and, for workers, its claim.
// The operator is a raw terminal registered as one: no harness marker, no launch credential,
// no live agent above it, and its own operator row. A process started inside an agent's tree
// is that agent and has its kind, never the human's. A caller orch cannot place is a session:
// the least it can be, never the human by default.
func CallerKindOf(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller) (types.CallerKind, error) {
	session := credential.Session
	id := credential.Launch
	if id.Set {
		claimed, err := launchClaimedBy(ctx, db, types.AgentId(id.Value), session)
		if err != nil {
			return "", err
		}
		if claimed {
			return orchd.CallerKindAgent, nil
		}
	}
	if session != nil || id.Set {
		return orchd.CallerKindSession, nil
	}
	return selfKindOf(ctx, thisHost, db, credential)
}

// launchClaimedBy reports whether the agent launched as id has claimed its row with this session.
func launchClaimedBy(ctx context.Context, db *store.Store, id types.AgentId, session *orchd.CallerSession) (bool, error) {
	row, err := db.AgentByID(ctx, id)
	if err != nil {
		return false, err
	}
	return row != nil && row.ClaimedAt.Set && row.SessionToken.Set && session != nil && session.SessionId.Set && row.SessionToken.Value == session.SessionId.Value, nil
}

// selfKindOf is the kind of the agent whose process tree the caller runs in, or a session when there
// is none.
func selfKindOf(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller) (types.CallerKind, error) {
	self, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil {
		return "", err
	}
	if self == nil {
		return orchd.CallerKindSession, nil
	}
	row, err := db.AgentByID(ctx, self.ID)
	if err != nil {
		return "", err
	}
	if row == nil {
		return orchd.CallerKindSession, nil
	}
	return row.Kind, nil
}

// RequireOperator returns an error unless the caller is the operator, the human's own terminal.
func RequireOperator(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, act string) error {
	kind, err := CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return err
	}
	if kind != orchd.CallerKindOperator {
		return fmt.Errorf("%s is the human's to run, from their own terminal.", act)
	}
	return nil
}
