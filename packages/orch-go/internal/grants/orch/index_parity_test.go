package orch_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/orch"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestOrchGrantsParity checks the calls of orch's own grants that touch no store against index.ts.
func TestOrchGrantsParity(t *testing.T) {
	ctx := context.Background()
	settings := types.GrantSettings{KeyName: "orch", ChallengeTTLMS: 1, CallTimeoutMS: 1, ApprovalTTLMS: 50}
	for _, call := range parity.Calls(t, "scripts/parity/grants/orch/index.ts") {
		guard := orch.OrchGrants(ctx, nil, settings, parity.Arg[bool](t, call, 0), func() time.Time { return time.UnixMilli(10) })
		switch call.Fn {
		case "orchGrants.signing":
			signing, err := guard.Signing(ctx)
			parity.SameResult(t, call, signing, err)
		case "orchGrants.signer":
			signer, err := guard.Signer(ctx)
			parity.SameResult(t, call, signer, err)
		case "orchGrants.challenge":
			challenge, err := guard.Challenge(ctx, "req")
			parity.SameResult(t, call, challenge, err)
		case "orchGrants.approveSigned":
			expires, err := guard.ApproveSigned(ctx, "req", "nonce", "sig")
			parity.SameResult(t, call, expires, err)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
