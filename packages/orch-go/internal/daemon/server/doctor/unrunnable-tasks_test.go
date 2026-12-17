package doctor_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
)

func TestCheckUnrunnableTasksReturnsQueueReadError(t *testing.T) {
	handle := storetest.Handle(t, t.TempDir())
	if err := handle.Get().Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := doctor.CheckUnrunnableTasks(context.Background(), handle.Get(), time.Now()); err == nil {
		t.Fatal("CheckUnrunnableTasks() returned a result for a failed queue read")
	}
}
