package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSigningViewOf(t *testing.T) {
	if view := signingViewOf(types.GrantSigning{Kind: "orch"}); view.Kind != "orch" || view.KeyName != nil {
		t.Fatalf("orch signing has no key name, got %v", view)
	}
	view := signingViewOf(types.GrantSigning{Kind: "garm", KeyName: "key"})
	if view.Kind != "garm" || view.KeyName == nil || *view.KeyName != "key" {
		t.Fatalf("got %v", view)
	}
}

func TestSignerTestAction(t *testing.T) {
	action := signerTestAction("abc")
	if action.Kind != "signer.test" || action.Params["test"] != "abc" {
		t.Fatalf("got %v", action)
	}
}

func TestSetAndTestSignerRefuseAnAgent(t *testing.T) {
	ctx := context.Background()
	if _, err := SetSigner(ctx, "", types.GrantSettings{}, wire.GrantSignerSetParams{}); err == nil || err.Error() != "only the human sets the signer: run orch settings in your own terminal, never from an agent." {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := TestSigner(ctx, "", types.GrantSettings{}, wire.GrantTestParams{}); err == nil || err.Error() != "only the human tests the signer: run orch grant test in your own terminal." {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestReadSignerSignature(t *testing.T) {
	var _ func(context.Context, types.OrchDir, types.GrantSettings) (wire.GrantSignerResult, error) = ReadSigner
}
