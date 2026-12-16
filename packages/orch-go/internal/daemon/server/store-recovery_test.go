package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReopenReplacedStoreLogsAndReopens(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	logger := logtest.NewRecorder()
	if err := server.ReopenReplacedStore(ctx, &links.Held{}, handle, types.OrchDir(dir), logger); err != nil {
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
