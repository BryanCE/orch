package authority_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"os"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// registerAsOperator registers this test process as a session agent labelled operator.
func registerAsOperator(ctx context.Context, t *testing.T, db *store.Store) {
	t.Helper()
	host, err := hosts.HostIdentity()
	if err != nil {
		t.Fatal(err)
	}
	startToken, ok := processidentity.OSProbe{}.StartToken(os.Getpid())
	if !ok {
		t.Fatal("cannot identify the test process")
	}
	if _, err := db.GetOrCreateSessionAgent(ctx, types.SessionAgentInput{
		Pid: int64(os.Getpid()), StartToken: startToken, HarnessID: "cli",
		Cwd: "/tmp", Label: "operator", Host: host, Now: 4,
	}); err != nil {
		t.Fatal(err)
	}
}

// ownProcess gives a credential that names no launch and no session this test process's pid.
func ownProcess(credential orchd.Caller) orchd.Caller {
	if !credential.Launch.Set && credential.Session == nil {
		credential.Pid = int64(os.Getpid())
	}
	return credential
}

func TestCallerParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	calls := parity.Calls(t, "scripts/parity/policy/caller.ts", dir)
	// The script registered its own process as the operator, and that process has exited. A credential that
	// names only a pid names the process that makes the call, so register this test process the same way and
	// let such a credential carry its pid.
	registerAsOperator(ctx, t, db)
	for _, call := range calls {
		switch call.Fn {
		case "callerKindOf":
			credential := ownProcess(parity.Arg[orchd.Caller](t, call, 0))
			got, err := authority.CallerKindOf(ctx, db, credential)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "requireOperator":
			credential := ownProcess(parity.Arg[orchd.Caller](t, call, 0))
			act := parity.Arg[string](t, call, 1)
			parity.SameError(t, call, authority.RequireOperator(ctx, db, credential, act))
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
