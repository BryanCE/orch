package storetest

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
)

// Handle opens the store of dir for one test, with a probe that sees no live process, and closes it
// when the test ends.
func Handle(t *testing.T, dir string) *store.Handle {
	t.Helper()
	handle, err := store.OpenHandle(context.Background(), dir, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatalf("open store handle: %v", err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	return handle
}
