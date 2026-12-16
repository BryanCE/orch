package types_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestStoreConstantsParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/types/store.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "GRANT_KINDS":
				parity.Same(t, call, []types.GrantKind{types.GrantKindSpawnNewSpace, types.GrantKindCommandRun, types.GrantKindGarmSigning, types.GrantKindSignerTest})
			case "SIGNER_KINDS":
				parity.Same(t, call, []types.SignerKind{types.SignerKindTPM, types.SignerKindPIN, types.SignerKindHello})
			case "KEY_ALGORITHMS":
				parity.Same(t, call, []types.KeyAlgorithm{types.KeyAlgorithmRSAPKCS1SHA256, types.KeyAlgorithmECDSAP256SHA256})
			case "GRANT_LAYERS":
				parity.Same(t, call, []types.GrantLayer{types.GrantLayerOrch, types.GrantLayerGarm})
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
