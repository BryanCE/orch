package doctor_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type runtimeObservationCase struct {
	Running    orchd.OrchRuntime `json:"running"`
	Resolved   *string           `json:"resolved"`
	Entrypoint *struct {
		Path    string                            `json:"path"`
		Runtime orchd.Optional[orchd.OrchRuntime] `json:"runtime"`
	} `json:"entrypoint"`
}

func TestRuntimeParity(t *testing.T) {
	calls := parity.LiveCalls(t, "scripts/parity/daemon/server/doctor/runtime.ts")
	for _, c := range calls {
		switch c.Fn {
		case "shebangRuntime":
			file := parity.Arg[string](t, c, 0)
			if !strings.HasPrefix(filepath.Base(filepath.Dir(file)), "orch-runtime-parity-") {
				t.Fatalf("unexpected parity temp path: %s", file)
			}
			t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(file)) })
			parity.Same(t, c, doctor.ShebangRuntime(file))
		case "checkRuntime":
			settings := parity.Arg[types.OrchSettings](t, c, 0)
			observation := parity.Arg[runtimeObservationCase](t, c, 1)
			observations := types.RuntimeObservations{
				Running: orchd.Some(observation.Running),
				Resolve: func(string) *string { return observation.Resolved },
				Entrypoint: func() *types.EntrypointObservation {
					if observation.Entrypoint == nil {
						return nil
					}
					return &types.EntrypointObservation{Path: observation.Entrypoint.Path, Runtime: observation.Entrypoint.Runtime}
				},
			}
			parity.Same(t, c, doctor.CheckRuntime(settings, observations, func(string) string { return "" }))
		default:
			t.Fatalf("unknown parity call %q", c.Fn)
		}
	}
}

func TestWriteShebangRuntime(t *testing.T) {
	file := filepath.Join(t.TempDir(), "orch")
	if err := os.WriteFile(file, []byte("#!/usr/bin/env node\nsource\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := doctor.WriteShebangRuntime(file, orchd.Deno); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "#!/usr/bin/env -S deno run -A\nsource\n" {
		t.Fatalf("unexpected contents: %q", contents)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	if err := os.WriteFile(reference, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(reference, 0o755); err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(reference)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != want.Mode().Perm() {
		t.Fatalf("mode %o, want %o: the mode chmod 0755 gives on this host", info.Mode().Perm(), want.Mode().Perm())
	}
}

func TestRuntimeObservationCaseJSONShape(t *testing.T) {
	var got runtimeObservationCase
	if err := json.Unmarshal([]byte(`{"running":"bun","resolved":null,"entrypoint":null}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Running != orchd.Bun || got.Resolved != nil || got.Entrypoint != nil {
		t.Fatalf("unexpected observation: %+v", got)
	}
}

func TestCheckRuntimeNamesNodeAsTheRuntimeAGoBinaryRunsUnder(t *testing.T) {
	settings := types.OrchSettings{}
	settings.Runtime = orchd.Bun
	nothingInstalled := types.RuntimeObservations{
		Resolve:    func(string) *string { return nil },
		Entrypoint: func() *types.EntrypointObservation { return nil },
	}
	got := doctor.CheckRuntime(settings, nothingInstalled, func(string) string { return "" })
	want := "declared runtime bun is not on PATH, so every harness shim spawn will fail; fix: orch doctor --fix, or re-record with orch setup --runtime node"
	if got.Status != types.CheckStatusFail || got.Detail != want {
		t.Fatalf("check = %+v, want detail %q", got, want)
	}
}
