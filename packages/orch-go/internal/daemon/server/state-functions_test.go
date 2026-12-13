package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBootState(t *testing.T) {
	entrypoint := filepath.Join(t.TempDir(), "entrypoint")
	contents := []byte("daemon code")
	if err := os.WriteFile(entrypoint, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	boot, err := BootState(func(string) string { return "" }, entrypoint, now)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(contents)
	if boot.CodeHash != hex.EncodeToString(sum[:])[:12] {
		t.Errorf("CodeHash = %q", boot.CodeHash)
	}
	if !boot.StartedAt.Equal(now) {
		t.Errorf("StartedAt = %s, want %s", boot.StartedAt, now)
	}

	override := filepath.Join(t.TempDir(), "override")
	if err := os.WriteFile(override, []byte("override"), 0o600); err != nil {
		t.Fatal(err)
	}
	boot, err = BootState(func(key string) string {
		if key == "ORCHD_ENTRYPOINT" {
			return override
		}
		return ""
	}, entrypoint, now)
	if err != nil {
		t.Fatal(err)
	}
	overrideHash := sha256.Sum256([]byte("override"))
	if boot.CodeHash != hex.EncodeToString(overrideHash[:])[:12] {
		t.Errorf("override CodeHash = %q", boot.CodeHash)
	}
}

func TestLeaseHolderIsAliveUnknownAgent(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	db, err := store.Open(ctx, directory, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close store: %v", err)
		}
	}()
	alive, err := LeaseHolderIsAlive(ctx, db, "missing")
	if err != nil {
		t.Fatal(err)
	}
	if alive {
		t.Fatal("unknown lease holder is alive")
	}
}

func TestSocketAnswersWithoutDaemon(t *testing.T) {
	if SocketAnswers(context.Background(), types.OrchDir(t.TempDir())) {
		t.Fatal("socket unexpectedly answered")
	}
}
