package server

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/testprobe"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReopenReplacedStoreLogsAndReopens(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle, err := store.OpenHandle(ctx, dir, time.Second, testprobe.Process{})
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	logger := logtest.NewRecorder()
	if err := ReopenReplacedStore(ctx, handle, types.OrchDir(dir), logger); err != nil {
		t.Fatal(err)
	}
	record, logged := logger.Last("store.replaced")
	if !logged {
		t.Fatal("the replacement was not logged")
	}
	if want := types.LogText(filepath.Join(dir, "orch.db")); record.Fields["path"] != want {
		t.Fatalf("path = %v, want %v", record.Fields["path"], want)
	}
	if record.Fields["bridgesDropped"] != types.LogValue(types.LogInt(0)) {
		t.Fatalf("bridgesDropped = %v, want 0", record.Fields["bridgesDropped"])
	}
}
