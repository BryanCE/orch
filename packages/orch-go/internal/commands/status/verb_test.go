package status

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdStatusVerbRefusesAPositional(t *testing.T) {
	if err := CmdStatusVerb(context.Background(), types.Services{}, []string{"extra"}); err == nil {
		t.Fatal("a positional was accepted")
	}
}
