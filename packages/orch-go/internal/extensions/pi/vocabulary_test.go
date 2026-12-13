package pi

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestVocabularyParity(t *testing.T) {
	for _, recorded := range parity.Calls(t, "scripts/parity/extensions/pi/vocabulary.ts") {
		switch recorded.Fn {
		case "PI_TOOLS":
			parity.Same(t, recorded, PiTools)
		case "PI_IDENTITY":
			parity.Same(t, recorded, PiIdentity)
		default:
			t.Fatalf("unknown parity value %q", recorded.Fn)
		}
	}
}
