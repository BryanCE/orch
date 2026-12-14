package orchd

import (
	"encoding/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelChoicesOfAbsentSettings(t *testing.T) {
	if got := modelChoicesOf(nil); got != "[null,null]" {
		t.Fatalf("modelChoicesOf(nil) = %s", got)
	}
}

func TestModelChoicesOfFollowsTheModelSettings(t *testing.T) {
	base := types.OrchSettings{}
	same := types.OrchSettings{}
	if modelChoicesOf(&base) != modelChoicesOf(&same) {
		t.Fatal("equal model settings gave different choices")
	}
	changed := types.OrchSettings{}
	changed.Defaults.Models = map[types.AdapterId]string{types.AdapterId("pi"): "other-model"}
	if modelChoicesOf(&base) == modelChoicesOf(&changed) {
		t.Fatal("a changed default model gave the same choices")
	}
}

func TestFieldsOfEncodesEveryValue(t *testing.T) {
	fields := orchlog.Fields(map[string]any{"pid": 42, "socket": nil, "reason": "backing store lock", "broken": make(chan int)})
	want := map[string]string{"pid": "42", "socket": "null", "reason": `"backing store lock"`, "broken": "null"}
	for key, expected := range want {
		got, ok := fields[key]
		if !ok {
			t.Fatalf("field %s missing", key)
		}
		if string(got) != expected {
			t.Errorf("field %s = %s, want %s", key, got, expected)
		}
		if !json.Valid(got) {
			t.Errorf("field %s is not JSON: %s", key, got)
		}
	}
}

func TestExitIsReplaceable(t *testing.T) {
	previous := exit
	defer func() { exit = previous }()
	code := -1
	exit = func(status int) { code = status }
	exit(7)
	if code != 7 {
		t.Fatalf("exit code = %d", code)
	}
}
