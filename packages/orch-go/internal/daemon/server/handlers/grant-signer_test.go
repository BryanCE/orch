package handlers_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSigningViewOf(t *testing.T) {
	orchView, err := handlers.XSigningViewOf(types.GrantSigning{Kind: "orch"})
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := orchView.Kind(); err != nil || kind != orchd.SigningViewKindOrch {
		t.Fatalf("orch signing has the orch kind, got %v %v", kind, err)
	}
	garmView, err := handlers.XSigningViewOf(types.GrantSigning{Kind: types.SignerKindTPM, KeyName: "key"})
	if err != nil {
		t.Fatal(err)
	}
	variant, err := garmView.Variant()
	if err != nil {
		t.Fatal(err)
	}
	switch signer := variant.(type) {
	case orchd.SignerView:
		if signer.Kind != orchd.SignerKindTpm || signer.KeyName != "key" {
			t.Fatalf("got %+v", signer)
		}
	case orchd.SigningViewOrch:
		t.Fatalf("got %+v", variant)
	}
}

func TestSignerTestAction(t *testing.T) {
	action := handlers.XSignerTestAction("abc")
	if action.Kind != "signer.test" || action.Params["test"] != "abc" {
		t.Fatalf("got %v", action)
	}
}

func TestSetAndTestSignerRefuseAnAgent(t *testing.T) {
	ctx := context.Background()
	if _, err := handlers.SetSigner(ctx, nil, types.GrantSettings{}, wire.GrantSignerSetParams{}); err == nil || err.Error() != "only the human sets the signer: run orch settings in your own terminal, never from an agent." {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := handlers.TestSigner(ctx, nil, types.GrantSettings{}, wire.GrantTestParams{}); err == nil || err.Error() != "only the human tests the signer: run orch grant test in your own terminal." {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestReadSignerSignature(t *testing.T) {
	var _ func(context.Context, *server.DaemonState, types.GrantSettings) (wire.GrantSignerResult, error) = handlers.ReadSigner
}
