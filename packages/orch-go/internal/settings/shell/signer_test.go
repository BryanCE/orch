package shell_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestSignerNoteCoversEverySigner(t *testing.T) {
	for _, kind := range orchd.SignerKindValues {
		if shell.XSignerNote(kind) == "" {
			t.Errorf("no note for signer %q", kind)
		}
	}
}
