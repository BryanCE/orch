package store

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

const storeIdentityParityScript = "scripts/parity/store/store-identity.ts"

func TestStoreIdentityParity(t *testing.T) {
	ctx := t.Context()
	seeded := t.TempDir()
	calls := parity.Calls(t, storeIdentityParityScript, seeded)
	s, err := Open(ctx, seeded, time.Second)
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
	written, err := Open(ctx, fresh, time.Second)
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
	if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' || id[14] != '4' {
		return false
	}
	if id[19] != '8' && id[19] != '9' && id[19] != 'a' && id[19] != 'b' {
		return false
	}
	for i, char := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if char < '0' || char > '9' && char < 'a' || char > 'f' {
			return false
		}
	}
	return true
}
