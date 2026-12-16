package backends_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestUnplacedRegistrationParity(t *testing.T) {
	for _, call := range parity.LiveCalls(t, "scripts/parity/backends/registration.ts") {
		var backend struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(call.Args[0], &backend); err != nil {
			t.Fatal(err)
		}
		harness := parity.Arg[string](t, call, 1)
		key := parity.Arg[string](t, call, 2)
		opts := parity.Arg[types.BackendSpawnOpts](t, call, 3)
		launched := parity.Arg[backends.LaunchedAgent](t, call, 4)
		var expected struct {
			Cwd string  `json:"cwd"`
			Now float64 `json:"now"`
		}
		if err := json.Unmarshal(call.Result, &expected); err != nil {
			t.Fatal(err)
		}
		got := backends.UnplacedRegistration(expected.Cwd, expected.Now, types.BackendId(backend.ID), types.AdapterId(harness), key, opts, launched)
		parity.Same(t, call, got)
	}
}
