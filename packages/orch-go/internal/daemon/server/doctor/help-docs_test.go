package doctor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckHelpDocs(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "help"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "help", "status.md"), []byte("help"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := CheckHelpDocs(root, []string{"status"})
	if got.Status != types.CheckStatusOk || got.Detail != "1 commands documented" {
		t.Fatalf("present docs: %#v", got)
	}
	got = CheckHelpDocs(root, []string{"status", "missing"})
	if got.Status != types.CheckStatusFail || got.Detail != "missing: "+filepath.Join(root, "help", "missing.md") {
		t.Fatalf("missing docs: %#v", got)
	}
}
