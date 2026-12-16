package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCodexAdapterCapabilities(t *testing.T) {
	adapter := adapters.CodexAdapterValue()
	if adapter.Id != orchd.Codex {
		t.Fatalf("adapter id = %q", adapter.Id)
	}
	if adapter.Acp == nil {
		t.Fatal("Codex has no ACP role")
	}
	if adapter.Resume == nil {
		t.Fatal("Codex has no resume role")
	}
	if adapter.SessionView == nil {
		t.Fatal("Codex has no session view role")
	}
	if adapter.Shim == nil {
		t.Fatal("Codex has no shim role")
	}
	if got, want := mustArgv(t)((&adapters.XcodexAdapter{}).InteractiveArgv(types.SpawnOpts{})), []string{"codex"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("interactive argv = %#v, want %#v", got, want)
	}
	got := (&adapters.XcodexAdapter{}).Message(types.MessageRequest{Key: "session", Text: "hello"})
	if want := []string{"codex", "exec", "resume", "session", "hello"}; !reflect.DeepEqual(got.Argv, want) {
		t.Fatalf("message argv = %#v, want %#v", got.Argv, want)
	}
}
