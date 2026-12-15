package storetest

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// Handle opens the store of dir for one test, with a probe that sees no live process, and closes it
// when the test ends.
func Handle(t *testing.T, dir string) *store.Handle {
	t.Helper()
	handle, err := store.OpenHandle(context.Background(), dir, time.Second)
	if err != nil {
		t.Fatalf("open store handle: %v", err)
	}
	t.Cleanup(func() {
		if err := handle.Close(); err != nil {
			t.Errorf("close store handle: %v", err)
		}
	})
	return handle
}
