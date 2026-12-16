package processidentity_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestRecordedInstanceIsLiveChild(t *testing.T) {
	processtest.HoldChild()
	child := processtest.StartChild(t, "TestRecordedInstanceIsLiveChild")
	process := types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(child.Process.Pid)}}
	if !processidentity.RecordedInstanceIsLive(t.Context(), process, processidentity.OSProbe{}) {
		t.Fatal("started child was not live")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	if processidentity.RecordedInstanceIsLive(t.Context(), process, processidentity.OSProbe{}) {
		t.Fatal("ended child was live")
	}
}
