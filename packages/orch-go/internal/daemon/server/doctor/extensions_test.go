package doctor

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckExtensionStalenessParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/extensions.ts", dir)
	for _, call := range calls {
		orchDir := parity.Arg[string](t, call, 0)
		bundlePath := parity.Arg[string](t, call, 1)
		packageRoot := parity.Arg[string](t, call, 2)
		db, err := store.Open(context.Background(), orchDir, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		got, checkErr := CheckExtensionStaleness(context.Background(), types.OrchDir(orchDir), db, packageRoot, bundlePath)
		if closeErr := db.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		if checkErr != nil {
			t.Fatal(checkErr)
		}
		parity.Same(t, call, got)
	}
}
