package handlers

import (
	"regexp"
	"strings"
	"testing"
)

func TestRandomUUIDIsVersion4(t *testing.T) {
	id, err := randomUUID()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(id) {
		t.Errorf("not a version 4 uuid: %q", id)
	}
}

func TestAbortHintNamesTheAgent(t *testing.T) {
	hint := abortHint("scout")
	if !strings.Contains(hint, "orch abort scout") || !strings.Contains(hint, "orch close scout") {
		t.Errorf("hint = %q", hint)
	}
}
