package self_test

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
)

func TestSpaceOfAgentReturnsStoreReadError(t *testing.T) {
	handle := storetest.Handle(t, t.TempDir())
	if err := handle.Get().Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := self.SpaceOfAgent(context.Background(), handle.Get(), "agent"); err == nil {
		t.Fatal("SpaceOfAgent() returned no error for a failed store read")
	}
}
