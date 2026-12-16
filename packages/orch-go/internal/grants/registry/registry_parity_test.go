package registry_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestRegistryParity compares local registry choices while garm has no signer and is unavailable.
func TestRegistryParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/grants/registry.ts", dir)
	orchDir := types.OrchDir(dir)
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	settings := types.GrantSettings{KeyName: "garm", ChallengeTTLMS: 1000, CallTimeoutMS: 1000, ApprovalTTLMS: 1000}
	getenv := func(name string) string {
		if name == "ORCH_GARM_BINARY" {
			return dir + "/parity-missing-garm"
		}
		return ""
	}
	runner := func(context.Context, run.Command) ([]byte, error) { return nil, nil }
	for _, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			composed, err := registry.GuardOf(ctx, orchDir, db, settings, func() time.Time { return time.UnixMilli(100) }, getenv, nil, "", "linux", "amd64", runner)
			if err != nil {
				t.Fatal(err)
			}
			var guard types.Guard = composed
			if isAgentGuardCall(call.Fn) {
				guard, err = registry.GuardFor(ctx, orchDir, db, settings, "agent-without-origin", func() time.Time { return time.UnixMilli(100) }, getenv, nil, "", "linux", "amd64", runner)
				if err != nil {
					t.Fatal(err)
				}
			}
			checkRegistryCall(ctx, t, guard, call)
		})
	}
}

// isAgentGuardCall reports whether a parity call runs against a guard for an agent with no origin.
func isAgentGuardCall(fn string) bool {
	switch fn {
	case "guardFor.signing", "guardFor.signer", "guardFor.pending", "guardFor.approve":
		return true
	}
	return false
}

// checkRegistryCall runs one parity call's guard method and compares its result with the TypeScript one.
func checkRegistryCall(ctx context.Context, t *testing.T, guard types.Guard, call parity.Call) {
	switch call.Fn {
	case "guardOf.signing", "guardFor.signing":
		got, callErr := guard.Signing(ctx)
		parity.SameResult(t, call, got, callErr)
	case "guardOf.signer", "guardFor.signer":
		got, callErr := guard.Signer(ctx)
		parity.SameResult(t, call, got, callErr)
	case "guardOf.pending", "guardFor.pending":
		got, callErr := guard.Pending(ctx)
		parity.SameResult(t, call, got, callErr)
	case "guardOf.approve", "guardFor.approve":
		got, callErr := guard.Approve(ctx, "missing-request")
		parity.SameResult(t, call, got, callErr)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}
