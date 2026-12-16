package shell_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestSignerNoteCoversEverySigner(t *testing.T) {
	for _, kind := range orchd.SignerKindValues {
		if shell.XSignerNote(kind) == "" {
			t.Errorf("no note for signer %q", kind)
		}
	}
}
