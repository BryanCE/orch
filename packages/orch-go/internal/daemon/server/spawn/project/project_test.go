package project

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestProjectDirectoryFallback(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if got, err := ProjectDirectory(ctx, db, nil, "/fallback"); err != nil || got != "/fallback" {
		t.Fatalf("ProjectDirectory(nil) = %q, %v", got, err)
	}
	missing := "missing"
	if got, err := ProjectDirectory(ctx, db, &missing, "/fallback"); err != nil || got != "/fallback" {
		t.Fatalf("ProjectDirectory(missing) = %q, %v", got, err)
	}
	if got, err := RecordedProject(ctx, db, missing); err != nil || got != nil {
		t.Fatalf("RecordedProject(missing) = %v, %v", got, err)
	}
}
