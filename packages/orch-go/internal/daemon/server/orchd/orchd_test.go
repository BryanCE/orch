package orchd

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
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

func TestLogFatalAndExitEndsThroughTheGivenExit(t *testing.T) {
	state := &server.DaemonState{Services: types.DaemonServices{Logger: logtest.NewRecorder()}}
	code := -1
	logFatalAndExit(state, "uncaught exception", errors.New("aborted"), func(status int) { code = status })
	if code != 1 {
		t.Fatalf("exit code = %d", code)
	}
	if !state.FatalLogged {
		t.Fatal("the crash was not marked logged")
	}
}
