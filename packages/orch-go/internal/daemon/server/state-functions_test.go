package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBootState(t *testing.T) {
	entrypoint := filepath.Join(t.TempDir(), "entrypoint")
	contents := []byte("daemon code")
	if err := os.WriteFile(entrypoint, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	boot, err := BootState(entrypoint, now)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(contents)
	if boot.Entrypoint != entrypoint || boot.CodeHash != hex.EncodeToString(sum[:])[:12] {
		t.Errorf("CodeHash = %q", boot.CodeHash)
	}
	if !boot.StartedAt.Equal(now) {
		t.Errorf("StartedAt = %s, want %s", boot.StartedAt, now)
	}
}

func TestLeaseHolderIsAliveUnknownAgent(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	handle := storetest.Handle(t, directory)
	db := handle.Get()
	alive, err := LeaseHolderIsAlive(ctx, processplace.NewLiveness(testprobe.Process{}, handle), db, "missing")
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
