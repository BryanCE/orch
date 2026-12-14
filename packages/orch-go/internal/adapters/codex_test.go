package adapters

import (
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCodexAdapterCapabilities(t *testing.T) {
	adapter := CodexAdapterValue()
	if adapter.Id != orchd.Codex {
		t.Fatalf("adapter id = %q", adapter.Id)
	}
	if _, ok := adapter.Acp.(types.AcpRole); !ok {
		t.Fatal("Codex ACP role does not implement AcpRole")
	}
	if _, ok := adapter.Resume.(types.ResumeRole); !ok {
		t.Fatal("Codex resume role does not implement ResumeRole")
	}
	if _, ok := adapter.SessionView.(types.SessionViewRole); !ok {
		t.Fatal("Codex session view role does not implement SessionViewRole")
	}
	if _, ok := adapter.Shim.(types.ShimRole); !ok {
		t.Fatal("Codex shim role does not implement ShimRole")
	}
	if got, want := mustArgv(t)((&CodexAdapter{}).InteractiveArgv(types.SpawnOpts{})), []string{"codex"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("interactive argv = %#v, want %#v", got, want)
	}
	got := (&CodexAdapter{}).Message(types.MessageRequest{Key: "session", Text: "hello"})
	if want := []string{"codex", "exec", "resume", "session", "hello"}; !reflect.DeepEqual(got.Argv, want) {
		t.Fatalf("message argv = %#v, want %#v", got.Argv, want)
	}
}
