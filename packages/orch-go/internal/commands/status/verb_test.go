package status

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCmdStatusVerbRefusesAPositional(t *testing.T) {
	if err := CmdStatusVerb(context.Background(), types.Services{Now: func() time.Time { return time.UnixMilli(0) }}, []string{"extra"}); err == nil {
		t.Fatal("a positional was accepted")
	}
}
