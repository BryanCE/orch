package unitctx_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/unitctx"
)

const storeSource = `package store

import "context"

type Store struct{}

func (*Store) Atomically(ctx context.Context, run func(ctx context.Context) error) error { return run(ctx) }
func (*Store) Read(ctx context.Context) error                                           { return nil }
`

const appSource = `package app

import (
	"context"
	"time"

	"example.test/app/internal/store"
)

type holder struct{ stored context.Context }

func accepted(ctx context.Context, s *store.Store) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		bounded, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		return s.Read(bounded)
	})
}

func background(ctx context.Context, s *store.Store) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		return s.Read(context.Background())
	})
}

func outer(ctx context.Context, s *store.Store) error {
	return s.Atomically(ctx, func(inner context.Context) error {
		return s.Read(ctx)
	})
}

func field(ctx context.Context, s *store.Store, h holder) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		return s.Read(h.stored)
	})
}
`

func module(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{"go.mod": "module example.test/app\n\ngo 1.26\n", "internal/store/store.go": storeSource, "internal/app/app.go": appSource}
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestOnlyTheUnitsContextIsAccepted(t *testing.T) {
	var out bytes.Buffer
	if code := unitctx.CheckRoot(module(t), &out); code != 1 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	text := out.String()
	for _, want := range []string{"app.go:22: context.Background()", "app.go:28: ctx", "app.go:34: h.stored"} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
	if n := strings.Count(text, "check:unitctx FAIL"); n != 3 {
		t.Errorf("%d findings, want 3 (the derived context is accepted):\n%s", n, text)
	}
}
