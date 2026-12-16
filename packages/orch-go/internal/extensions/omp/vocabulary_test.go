package omp_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/extensions/omp"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/omp/vocabulary.ts") {
		switch recorded.Fn {
		case "OMP_TOOLS":
			parity.Same(t, recorded, omp.OmpTools)
		case "OMP_IDENTITY":
			parity.Same(t, recorded, omp.OmpIdentity)
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}
