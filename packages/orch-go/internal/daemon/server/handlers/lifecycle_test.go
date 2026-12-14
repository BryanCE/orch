package handlers

import (
	"strings"
	"testing"
)

func TestAbortHintNamesTheAgent(t *testing.T) {
	hint := abortHint("scout")
	if !strings.Contains(hint, "orch abort scout") || !strings.Contains(hint, "orch close scout") {
		t.Errorf("hint = %q", hint)
	}
}
