package orchd

import (
	"testing"

	proto "github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestModelChoicesOfAbsentSettings(t *testing.T) {
	got, err := modelChoicesOf(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "[null,null]" {
		t.Fatalf("modelChoicesOf(nil) = %s", got)
	}
}

func TestModelChoicesOfFollowsTheModelSettings(t *testing.T) {
	base := types.OrchSettings{}
	same := types.OrchSettings{}
	baseChoices, err := modelChoicesOf(&base)
	if err != nil {
		t.Fatal(err)
	}
	sameChoices, err := modelChoicesOf(&same)
	if err != nil {
		t.Fatal(err)
	}
	if baseChoices != sameChoices {
		t.Fatal("equal model settings gave different choices")
	}
	changed := types.OrchSettings{}
	changed.Defaults.Models = make(map[types.AdapterId]string)
	changed.Defaults.Models[proto.Pi] = "other-model"
	changedChoices, err := modelChoicesOf(&changed)
	if err != nil {
		t.Fatal(err)
	}
	if baseChoices == changedChoices {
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
