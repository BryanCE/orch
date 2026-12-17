package storetest

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

// Handle opens the store of dir for one test, with a probe that sees no live process, and closes it
// when the test ends.
func Handle(t *testing.T, dir string) *store.Handle {
	t.Helper()
	handle, err := store.OpenHandle(t.Context(), dir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatalf("open store handle: %v", err)
	}
	t.Cleanup(func() {
		if err := handle.Close(t.Context()); err != nil {
			t.Errorf("close store handle: %v", err)
		}
	})
	return handle
}
