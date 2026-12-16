package store_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHostRowsParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/host-rows.ts", tsDir)
	s, err := store.Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		replayHostCall(t, ctx, s, call)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(ctx, goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	first := orchd.HostIdentity{Id: "host-a", Name: "alpha", Os: "linux"}
	second := orchd.HostIdentity{Id: "host-b", Name: "beta", Os: "windows"}
	writeHostFixtureRows(t, ctx, goStore, first, second)
	writeHostLinkRows(t, ctx, goStore, first, second)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/store/host-rows.ts", goDir, "--read-only")
	if len(goCalls) != len(calls) {
		t.Fatalf("Go store returned %d calls; TypeScript store returned %d", len(goCalls), len(calls))
	}
	compareHostCalls(t, calls, goCalls)
}

// replayHostCall runs one recorded call against the store and checks its result.
func replayHostCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "hostPlexers":
		replayHostPlexersCall(t, ctx, s, call)
	default:
		replayHostLookupCall(t, ctx, s, call)
	}
}

// replayHostLookupCall runs a recorded host reader that takes at most one host id or name.
func replayHostLookupCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "hostIdOfName":
		name := parity.Arg[string](t, call, 0)
		got, err := s.HostIDOfName(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "hostEventCursor":
		hostID := orchd.HostId(parity.Arg[string](t, call, 0))
		got, err := s.HostEventCursor(ctx, hostID)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "latestHostLink":
		hostID := orchd.HostId(parity.Arg[string](t, call, 0))
		got, err := s.LatestHostLink(ctx, hostID)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "hostOffline":
		hostID := orchd.HostId(parity.Arg[string](t, call, 0))
		got, err := s.HostOffline(ctx, hostID)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "linkedHosts":
		got, err := s.LinkedHosts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	default:
		t.Fatalf("unknown parity call %q", call.Fn)
	}
}

// replayHostPlexersCall runs a recorded hostPlexers call; a null argument becomes a nil filter.
func replayHostPlexersCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	var hostID *orchd.HostId
	var plexerID *types.BackendId
	if len(call.Args) > 0 && string(call.Args[0]) != "null" {
		value := orchd.HostId(parity.Arg[string](t, call, 0))
		hostID = &value
	}
	if len(call.Args) > 1 && string(call.Args[1]) != "null" {
		value := types.BackendId(parity.Arg[string](t, call, 1))
		plexerID = &value
	}
	got, err := s.HostPlexers(ctx, hostID, plexerID)
	if err != nil {
		t.Fatal(err)
	}
	parity.Same(t, call, got)
}

// writeHostFixtureRows writes the hosts, plexer rows and route bindings the fixture starts from.
func writeHostFixtureRows(t *testing.T, ctx context.Context, s *store.Store, first, second orchd.HostIdentity) {
	t.Helper()
	for i, host := range []orchd.HostIdentity{first, second} {
		if err := s.EnsureHost(ctx, host, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	// ensurePlexer is owned by T3a's agent-rows.go port; seed its row until that writer lands.
	if _, err := s.DB().Exec(ctx, store.Stmt("INSERT INTO plexers (id, name, enabled_at) VALUES (?, ?, ?)", "tmux", "tmux", 1)); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		host    orchd.HostId
		version string
		since   int64
	}{
		{first.Id, " 1.0 ", 10}, {first.Id, "1.0", 12}, {first.Id, "2.0", 15},
	} {
		if err := s.EnsureHostPlexer(ctx, step.host, "tmux", step.version, step.since); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		name string
		host orchd.HostIdentity
		at   int64
	}{
		{"alpha-route", first, 3}, {"beta-route", second, 4}, {"alpha-route", second, 5},
	} {
		if _, err := s.BindHostName(ctx, step.name, step.host, step.at); err != nil {
			t.Fatal(err)
		}
	}
}

// writeHostLinkRows writes the host links, event cursors and route removals that follow the fixture.
func writeHostLinkRows(t *testing.T, ctx context.Context, s *store.Store, first, second orchd.HostIdentity) {
	t.Helper()
	if err := s.OpenHostLink(ctx, first.Id, 20); err != nil {
		t.Fatal(err)
	}
	if err := s.TouchHostLink(ctx, first.Id, 22); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseHostLink(ctx, first.Id, 22); err != nil {
		t.Fatal(err)
	}
	if err := s.OpenHostLink(ctx, second.Id, 30); err != nil {
		t.Fatal(err)
	}
	if err := s.SetHostEventCursor(ctx, second.Id, orchd.EventLogPlace{Log: "log-b", Seq: 7}); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseOrphanedHostLinks(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.SetHostEventCursor(ctx, first.Id, orchd.EventLogPlace{Log: "log-a", Seq: 4}); err != nil {
		t.Fatal(err)
	}
	if err := s.ForgetHostEventCursor(ctx, first.Id); err != nil {
		t.Fatal(err)
	}
	if err := s.UnbindHostName(ctx, "beta-route"); err != nil {
		t.Fatal(err)
	}
}

// compareHostCalls checks that the Go store recorded the same calls, in the same order, as the TypeScript store.
func compareHostCalls(t *testing.T, calls, goCalls []parity.Call) {
	t.Helper()
	for i := range calls {
		if calls[i].Fn != goCalls[i].Fn {
			t.Fatalf("call %d = %q, want %q", i, goCalls[i].Fn, calls[i].Fn)
		}
		parity.Same(t, calls[i], goCalls[i].Result)
	}
}
