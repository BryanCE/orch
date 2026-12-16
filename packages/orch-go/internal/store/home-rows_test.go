package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func homeSpace(id string) types.HomeSubject {
	return types.SpaceHome{Space: types.SpaceId(id)}
}

func homePack(id string) types.HomeSubject {
	return types.PackHome{Root: types.AgentId(id)}
}

func TestHomeRowsParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/home-rows.ts", tsDir)
	s, err := store.Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		replayHomeCall(t, s, call)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	writeHomeFixture(t, goDir)

	goCalls := parity.Calls(t, "scripts/parity/store/home-rows.ts", goDir, "--read-only")
	if len(goCalls) != len(calls) {
		t.Fatalf("Go store returned %d calls; TypeScript store returned %d", len(goCalls), len(calls))
	}
	for i := range calls {
		if calls[i].Fn != goCalls[i].Fn {
			t.Fatalf("call %d = %q, want %q", i, goCalls[i].Fn, calls[i].Fn)
		}
		parity.Same(t, calls[i], goCalls[i].Result)
	}
}

func replayHomeCall(t *testing.T, s *store.Store, call parity.Call) {
	ctx := t.Context()
	switch call.Fn {
	case "homeHandle":
		subject, err := types.ParseHomeSubject(call.Args[0])
		if err != nil {
			t.Fatal(err)
		}
		plexerID := types.BackendId(parity.Arg[string](t, call, 1))
		got, err := s.HomeHandle(ctx, subject, plexerID)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	default:
		t.Fatalf("unknown parity call %q", call.Fn)
	}
}

func writeHomeFixture(t *testing.T, dir string) {
	ctx := t.Context()
	goStore, err := store.Open(ctx, dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedHomeFixture(t, goStore)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}
}

func seedHomeFixture(t *testing.T, goStore *store.Store) {
	t.Helper()
	ctx := t.Context()
	host := orchd.HostIdentity{Id: "host-a", Name: "alpha", Os: "linux"}
	steps := []func() error{
		func() error { return goStore.InsertSpace(ctx, "space-a", "alpha", "", 1) },
		func() error { return goStore.InsertSpace(ctx, "space-b", "beta", "", 2) },
		func() error { return goStore.InsertSpace(ctx, "espace-é", "café", "", 3) },
		func() error { return goStore.EnsureHarness(ctx, "claude", "claude", nil) },
		func() error {
			_, err := goStore.InsertAgent(ctx, types.AgentInput{ID: "pack-a", HarnessID: "claude", Host: host, Cwd: "/work/a", Name: "pack-a", CreatedAt: 4})
			return err
		},
		func() error { return goStore.RecordHome(ctx, homeSpace("space-a"), "tmux", "h-1", 10) },
		func() error { return goStore.RecordHome(ctx, homeSpace("space-b"), "zellij", "z-1", 11) },
		func() error { return goStore.RecordHome(ctx, homePack("pack-a"), "tmux", "p-1", 12) },
		func() error { return goStore.RecordHome(ctx, homeSpace("espace-é"), "tmux", "h-2", 13) },
		func() error { return goStore.ClearHome(ctx, homeSpace("space-b")) },
		func() error { return goStore.RecordHome(ctx, homeSpace("space-b"), "tmux", "h-3", 14) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
}
