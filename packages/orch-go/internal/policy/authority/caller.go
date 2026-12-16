package authority

import (
	"context"
	"fmt"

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
func CallerKindOf(ctx context.Context, db *store.Store, credential orchd.Caller) (types.CallerKind, error) {
	session := credential.Session
	id := credential.Launch.Pointer()
	if id != nil {
		row, err := db.AgentByID(ctx, *id)
		if err != nil {
			return "", err
		}
		if row != nil && row.ClaimedAt.Set && row.SessionToken.Set && session != nil && session.SessionId.Set && row.SessionToken.Value == session.SessionId.Value {
			return orchd.CallerKindAgent, nil
		}
	}
	if session != nil || id != nil {
		return orchd.CallerKindSession, nil
	}
	self, err := selfid.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return "", err
	}
	if self != nil {
		row, err := db.AgentByID(ctx, self.ID)
		if err != nil {
			return "", err
		}
		if row != nil {
			return row.Kind, nil
		}
	}
	return orchd.CallerKindSession, nil
}

// RequireOperator returns an error unless the caller is the operator, the human's own terminal.
func RequireOperator(ctx context.Context, db *store.Store, credential orchd.Caller, act string) error {
	kind, err := CallerKindOf(ctx, db, credential)
	if err != nil {
		return err
	}
	if kind != orchd.CallerKindOperator {
		return fmt.Errorf("%s is the human's to run, from their own terminal.", act)
	}
	return nil
}
