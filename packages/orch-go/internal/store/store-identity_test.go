package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"regexp"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

const storeIdentityParityScript = "scripts/parity/store/store-identity.ts"

// storeIDPattern matches a lowercase version 4 UUID with an RFC 4122 variant nibble.
var storeIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestStoreIdentityParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, storeIdentityParityScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.StoreID(ctx, time.UnixMilli(0))
	if err != nil {
		t.Fatal(err)
	}
	if again, err := s.StoreID(ctx, time.UnixMilli(0)); err != nil {
		t.Fatal(err)
	} else if again != id {
		t.Fatalf("store id changed: %q != %q", again, id)
	}
	parity.Same(t, calls[0], storeIDFormatValid(id))
	parity.Same(t, calls[1], "<minted-1>")
	parity.Same(t, calls[2], "<minted-1>")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := written.StoreID(ctx, time.UnixMilli(0)); err != nil {
		t.Fatal(err)
	}
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	requireParityCalls(t, calls, parity.Calls(t, storeIdentityParityScript, fresh, "--read-only"))
}

func storeIDFormatValid(id string) bool {
	return storeIDPattern.MatchString(id)
}
