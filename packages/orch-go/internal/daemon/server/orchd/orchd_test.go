package orchd

import (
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
