package runtime_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestRunningRuntimeVersionTables(t *testing.T) {
	cases := []struct {
		name     string
		versions map[string]string
		want     orchd.OrchRuntime
	}{
		{name: "bun wins", versions: map[string]string{"bun": "1", "deno": "2"}, want: orchd.Bun},
		{name: "deno", versions: map[string]string{"deno": "2"}, want: orchd.Deno},
		{name: "node fallback", versions: map[string]string{"node": "22"}, want: orchd.Node},
		{name: "empty values", versions: map[string]string{"bun": "", "deno": ""}, want: orchd.Node},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := runtime.RunningRuntime(test.versions); got != test.want {
				t.Fatalf("RunningRuntime(%v) = %q, want %q", test.versions, got, test.want)
			}
		})
	}
}
