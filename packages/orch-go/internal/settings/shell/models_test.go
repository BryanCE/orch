package shell

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEditModelsSignature(t *testing.T) {
	var edit func(context.Context, *Session, composition.HarnessOffers, types.EditingState) error = EditModels
	if edit == nil {
		t.Fatal("EditModels is nil")
	}
}
