package sinks_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/notify/sinks"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestDingParity(t *testing.T) {
	// The script recorded the real environment's PATH, so the Go side reads the same one.
	getenv := os.Getenv
	for _, call := range parity.Calls(t, "scripts/parity/notify/ding.ts") {
		var got any
		switch call.Fn {
		case "soundTierBinaries":
			got = sinks.SoundTierBinaries()
		case "soundAvailable":
			got = sinks.SoundAvailable(getenv)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}

// writePlayers puts an empty executable for each tier's player in directory.
func writePlayers(t *testing.T, directory string, tiers []sinks.SoundTier) {
	t.Helper()
	name, mode := "%s", os.FileMode(0o700)
	if runtime.GOOS == "windows" {
		name, mode = "%s.EXE", 0o600
	}
	for _, tier := range tiers {
		if err := os.WriteFile(filepath.Join(directory, fmt.Sprintf(name, tier.Bin())), nil, mode); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPlayDingRunsPlayersInSourceOrder(t *testing.T) {
	current := sinks.TiersFor(host.HostOsCurrent())
	directory := t.TempDir()
	writePlayers(t, directory, current.Tiers())
	env := map[string]string{"PATH": directory, "ORCH_DING_SOUND": "/recorded/sound"}
	getenv := func(key string) string { return env[key] }
	var tried []string
	var bell string
	played, err := sinks.PlayDing(context.Background(), getenv, func(path string) bool { return path == "/recorded/sound" }, func(_ context.Context, name string, args ...string) ([]byte, error) {
		tried = append(tried, name+" "+strings.Join(args, " "))
		if len(tried) < len(current.Tiers()) {
			return nil, os.ErrNotExist
		}
		return nil, nil
	}, func(device string) error { bell = device; return nil })
	if err != nil || !played || bell != "" || len(tried) != len(current.Tiers()) {
		t.Fatalf("played=%t err=%v bell=%q tried=%q", played, err, bell, tried)
	}
	for index, tier := range current.Tiers() {
		want := tier.Bin() + " " + strings.Join(tier.Args("/recorded/sound"), " ")
		if tried[index] != want {
			t.Fatalf("try %d = %q, want %q", index, tried[index], want)
		}
	}
}

func TestPlayDingFallsBackToBell(t *testing.T) {
	var rung string
	started := false
	played, err := sinks.PlayDing(context.Background(), func(string) string { return "" }, func(string) bool { return false }, func(context.Context, string, ...string) ([]byte, error) { started = true; return nil, nil }, func(device string) error { rung = device; return nil })
	if err != nil || played || started || rung == "" {
		t.Fatalf("played=%t err=%v started=%t rung=%q", played, err, started, rung)
	}
}
