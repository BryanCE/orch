package types

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStoreConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/store.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "GRANT_KINDS":
				parity.Same(t, call, []GrantKind{grantKindSpawnNewSpace, GrantKindCommandRun, grantKindGarmSigning, grantKindSignerTest})
			case "SIGNER_KINDS":
				parity.Same(t, call, []SignerKind{SignerKindTPM, SignerKindPIN, signerKindHello})
			case "KEY_ALGORITHMS":
				parity.Same(t, call, []keyAlgorithm{keyAlgorithmRSAPKCS1SHA256, keyAlgorithmECDSAP256SHA256})
			case "GRANT_LAYERS":
				parity.Same(t, call, []GrantLayer{GrantLayerOrch, GrantLayerGarm})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
