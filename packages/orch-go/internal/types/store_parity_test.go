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
				parity.Same(t, call, []GrantKind{GrantKindSpawnNewSpace, GrantKindCommandRun, GrantKindGarmSigning, GrantKindSignerTest})
			case "SIGNER_KINDS":
				parity.Same(t, call, []SignerKind{SignerKindTPM, SignerKindPIN, SignerKindHello})
			case "KEY_ALGORITHMS":
				parity.Same(t, call, []KeyAlgorithm{KeyAlgorithmRSAPKCS1SHA256, KeyAlgorithmECDSAP256SHA256})
			case "GRANT_LAYERS":
				parity.Same(t, call, []GrantLayer{GrantLayerOrch, GrantLayerGarm})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
