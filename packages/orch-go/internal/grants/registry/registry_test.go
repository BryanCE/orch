package registry_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/registry"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func openRegistryTestStore(t *testing.T) (context.Context, types.OrchDir, *store.Store, types.GrantSettings, func(string) string, run.Runner) {
	t.Helper()
	ctx := context.Background()
	orchDir := types.OrchDir(t.TempDir())
	db, err := store.Open(ctx, string(orchDir), time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(t.Context()) })
	settings := types.GrantSettings{KeyName: "garm", ChallengeTTLMS: 1000, CallTimeoutMS: 1000, ApprovalTTLMS: 1000}
	getenv := func(name string) string {
		if name == "ORCH_GARM_BINARY" {
			return filepath.Join(string(orchDir), "missing-garm")
		}
		return ""
	}
	runner := func(context.Context, run.Command) ([]byte, error) { return nil, nil }
	return ctx, orchDir, db, settings, getenv, runner
}

func TestGuardOfDefaultsToUnchosenOrchGrants(t *testing.T) {
	ctx, orchDir, db, settings, getenv, runner := openRegistryTestStore(t)
	guard, err := registry.GuardOf(ctx, orchDir, db, settings, func() time.Time { return time.UnixMilli(100) }, getenv, nil, "", "linux", "amd64", runner)
	if err != nil {
		t.Fatal(err)
	}
	signing, err := guard.Signing(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if signing != nil {
		t.Fatalf("unexpected signing before a layer was chosen: %#v", signing)
	}
	pending, err := guard.Pending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("unexpected pending requests: %#v", pending)
	}
}

func TestGuardForUsesLocalGuardWhenAgentHasNoOrigin(t *testing.T) {
	ctx, orchDir, db, settings, getenv, runner := openRegistryTestStore(t)
	guard, err := registry.GuardFor(ctx, orchDir, db, settings, "agent-without-origin", func() time.Time { return time.UnixMilli(200) }, getenv, nil, "", "linux", "amd64", runner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := guard.Signing(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestSetSigningChoosesOrchLayer(t *testing.T) {
	ctx, orchDir, db, settings, getenv, runner := openRegistryTestStore(t)
	guard, err := registry.GuardOf(ctx, orchDir, db, settings, func() time.Time { return time.UnixMilli(300) }, getenv, nil, "", "linux", "amd64", runner)
	if err != nil {
		t.Fatal(err)
	}
	step, err := guard.SetSigning(ctx, types.SigningChoice("orch"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if step.State != "set" || step.Signing == nil || step.Signing.Kind != types.SignerKind("orch") {
		t.Fatalf("unexpected signing step: %#v", step)
	}
	layer, err := db.SelectGrantLayer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if layer == nil || *layer != types.GrantLayerOrch {
		t.Fatalf("selected layer = %#v", layer)
	}
}
