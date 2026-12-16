package adapters_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelCatalogueForgetParity(t *testing.T) {
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/adapters/model-catalogue.ts", dir)
	ctx := context.Background()
	database, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	binary := "fixture@1"
	if err := database.WriteCatalogue(ctx, "fixture models", types.StoredCatalogue{Binary: orchd.Some(binary), At: 7, Stdout: "model-a\n"}); err != nil {
		t.Fatal(err)
	}
	catalogue := adapters.CreateModelCatalogue(ctx, types.OrchDir(dir), adapters.CatalogueDependencies{Store: database, Logger: logtest.Discard{}})
	for _, call := range calls {
		switch call.Fn {
		case "forget":
			if err := catalogue.Forget(); err != nil {
				t.Fatal(err)
			}
			got, err := database.ReadCatalogues(ctx)
			if err != nil {
				t.Fatal(err)
			}
			parity.SameResult(t, call, got, nil)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}
