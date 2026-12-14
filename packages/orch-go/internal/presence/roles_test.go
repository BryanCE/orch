package presence

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCaptureRolesParity(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for _, call := range parity.Calls(t, "scripts/parity/presence/roles.ts", dir) {
		agentID := parity.Arg[string](t, call, 0)
		request := parity.Arg[types.CaptureRequest](t, call, 1)
		var got types.CapturedOutput
		var readErr error
		switch call.Fn {
		case "createCaptureRole.read":
			got, readErr = CreateCaptureRole(db).Read(ctx, agentID, request)
		case "createBackendCaptureRole.read":
			got, readErr = backends.CaptureThrough("test", nil).Read(ctx, agentID, request)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		if readErr != nil {
			parity.Same(t, call, readErr)
		} else {
			parity.Same(t, call, got)
		}
	}
}
