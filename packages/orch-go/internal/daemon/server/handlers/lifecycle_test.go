package handlers_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"strings"
	"testing"
)

func TestAbortHintNamesTheAgent(t *testing.T) {
	hint := handlers.XAbortHint("scout")
	if !strings.Contains(hint, "orch abort scout") || !strings.Contains(hint, "orch close scout") {
		t.Errorf("hint = %q", hint)
	}
}
