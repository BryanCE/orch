package shell_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestEditModelsSignature(t *testing.T) {
	var edit func(context.Context, *shell.Session, composition.HarnessOffers, types.EditingState) error = shell.XEditModels
	if edit == nil {
		t.Fatal("EditModels is nil")
	}
}
