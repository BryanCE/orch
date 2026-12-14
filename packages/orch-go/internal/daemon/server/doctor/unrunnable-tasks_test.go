package doctor

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestCheckUnrunnableTasksParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/unrunnable-tasks.ts", dir)
	s, err := store.Open(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for _, c := range calls {
		if c.Fn != "CheckUnrunnableTasks" {
			t.Fatalf("unknown parity function %q", c.Fn)
		}
		at := parity.Arg[float64](t, c, 0)
		got, err := checkUnrunnableTasks(context.Background(), s, time.UnixMilli(int64(at)))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, c, got)
	}
}
