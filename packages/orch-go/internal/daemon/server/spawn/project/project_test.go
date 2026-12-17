package project_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestProjectDirectoryFallback(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, t.TempDir(), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })

	if got, err := project.ProjectDirectory(ctx, db, orchd.Optional[string]{}, "/fallback"); err != nil || got != "/fallback" {
		t.Fatalf("ProjectDirectory(nil) = %q, %v", got, err)
	}
	missing := "missing"
	if got, err := project.ProjectDirectory(ctx, db, orchd.Some(missing), "/fallback"); err != nil || got != "/fallback" {
		t.Fatalf("ProjectDirectory(missing) = %q, %v", got, err)
	}
	if got, err := project.RecordedProject(ctx, db, types.AgentId(missing)); err != nil || got.Set {
		t.Fatalf("RecordedProject(missing) = %v, %v", got, err)
	}
}
