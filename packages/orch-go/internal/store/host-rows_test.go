package store

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHostRowsParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/host-rows.ts", tsDir)
	s, err := Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		switch call.Fn {
		case "hostIdOfName":
			name := parity.Arg[string](t, call, 0)
			got, err := s.HostIDOfName(ctx, name)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got.Pointer())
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
		case "hostPlexers":
			var hostID *orchd.HostId
			var plexerID *string
			if len(call.Args) > 0 && string(call.Args[0]) != "null" {
				value := orchd.HostId(parity.Arg[string](t, call, 0))
				hostID = &value
			}
			if len(call.Args) > 1 && string(call.Args[1]) != "null" {
				value := parity.Arg[string](t, call, 1)
				plexerID = &value
			}
			got, err := s.HostPlexers(ctx, hostID, plexerID)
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
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := Open(ctx, goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	first := orchd.HostIdentity{Id: "host-a", Name: "alpha", Os: "linux"}
	second := orchd.HostIdentity{Id: "host-b", Name: "beta", Os: "windows"}
	for i, host := range []orchd.HostIdentity{first, second} {
		if err := goStore.EnsureHost(ctx, host, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	// ensurePlexer is owned by T3a's agent-rows.go port; seed its row until that writer lands.
	if _, err := goStore.db.Exec(ctx, stmt("INSERT INTO plexers (id, name, enabled_at) VALUES (?, ?, ?)", "tmux", "tmux", 1)); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		host    orchd.HostId
		version string
		since   int64
	}{
		{first.Id, " 1.0 ", 10}, {first.Id, "1.0", 12}, {first.Id, "2.0", 15},
	} {
		if err := goStore.EnsureHostPlexer(ctx, step.host, "tmux", step.version, step.since); err != nil {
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
		if _, err := goStore.BindHostName(ctx, step.name, step.host, step.at); err != nil {
			t.Fatal(err)
		}
	}
	if err := goStore.OpenHostLink(ctx, first.Id, 20); err != nil {
		t.Fatal(err)
	}
	if err := goStore.TouchHostLink(ctx, first.Id, 22); err != nil {
		t.Fatal(err)
	}
	if err := goStore.CloseHostLink(ctx, first.Id, 22); err != nil {
		t.Fatal(err)
	}
	if err := goStore.OpenHostLink(ctx, second.Id, 30); err != nil {
		t.Fatal(err)
	}
	if err := goStore.SetHostEventCursor(ctx, second.Id, orchd.EventLogPlace{Log: "log-b", Seq: 7}); err != nil {
		t.Fatal(err)
	}
	if err := goStore.CloseOrphanedHostLinks(ctx); err != nil {
		t.Fatal(err)
	}
	if err := goStore.SetHostEventCursor(ctx, first.Id, orchd.EventLogPlace{Log: "log-a", Seq: 4}); err != nil {
		t.Fatal(err)
	}
	if err := goStore.ForgetHostEventCursor(ctx, first.Id); err != nil {
		t.Fatal(err)
	}
	if err := goStore.UnbindHostName(ctx, "beta-route"); err != nil {
		t.Fatal(err)
	}
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/store/host-rows.ts", goDir, "--read-only")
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
