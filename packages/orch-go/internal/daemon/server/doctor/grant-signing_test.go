package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckGrantSigningUnreadableSettings(t *testing.T) {
	got := doctor.CheckGrantSigning(context.Background(), "/orch", nil, nil, time.Now, nil, nil, "", "", "", nil)
	if got.Id != doctor.GrantSigningID || got.Label != doctor.GrantSigningLabel || got.Status != types.CheckStatusSkip || got.Detail != "settings.json is unreadable, so orch cannot ask garm" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestGrantSigningResults(t *testing.T) {
	cases := []struct {
		name    string
		signing *types.GrantSigning
		failure string
		status  types.CheckStatus
		detail  string
	}{
		{name: "failure", failure: "broken guard", status: types.CheckStatusFail, detail: "no grant can be approved: broken guard"},
		{name: "unchosen", status: types.CheckStatusWarn, detail: "not chosen: no grant can be approved. Choose in orch settings, on the grants.signer row"},
		{name: "orch", signing: &types.GrantSigning{Kind: types.SignerKind("orch")}, status: types.CheckStatusOk, detail: "level 1, orch's own grants: your answer in your own terminal approves a grant. garm with a signer is stronger: choose tpm, pin or hello on the grants.signer row"},
		{name: "garm", signing: &types.GrantSigning{Kind: types.SignerKindPIN}, status: types.CheckStatusOk, detail: "level 2, garm: your pin key signs every grant; orch grant test checks it"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := doctor.GrantSigningResult(testCase.signing, testCase.failure)
			if got.Status != testCase.status || got.Detail != testCase.detail {
				t.Fatalf("unexpected result: %#v", got)
			}
		})
	}
}
