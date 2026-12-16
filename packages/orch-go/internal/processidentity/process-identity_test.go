package processidentity_test

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestProcessIdentityParity(t *testing.T) {
	pid := os.Getpid()
	calls := parity.Calls(t, "scripts/parity/process-identity.ts", strconv.Itoa(pid))
	for _, call := range calls {
		switch call.Fn {
		case "pidAlive":
			parity.Same(t, call, util.PIDAlive(pid))
		case "pidStampedWith":
			parity.Same(t, call, processidentity.PidStampedWith("ORCH_PARITY_NONEXISTENT", "value"))
		case "linuxTtyOf":
			parity.Same(t, call, processidentity.LinuxTtyOf(pid))
		case "processStartToken":
			token, ok := processidentity.OSProbe{}.StartToken(pid)
			if ok {
				parity.Same(t, call, token)
			} else {
				parity.Same(t, call, json.RawMessage("null"))
			}
		case "freshStartToken":
			token, ok := processidentity.OSProbe{}.StartToken(pid)
			if ok {
				parity.Same(t, call, token)
			} else {
				parity.Same(t, call, json.RawMessage("null"))
			}
		case "ancestorPids":
			parity.Same(t, call, processidentity.AncestorPids(pid))
		case "recordedInstanceIsLive":
			parity.Same(t, call, processidentity.RecordedInstanceIsLive(types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(pid)}}, processidentity.OSProbe{}))
		default:
			t.Fatalf("unknown parity function %s", call.Fn)
		}
	}
}

func TestRecordedInstanceIsLiveChild(t *testing.T) {
	processtest.HoldChild()
	child := processtest.StartChild(t, "TestRecordedInstanceIsLiveChild")
	process := types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(child.Process.Pid)}}
	if !processidentity.RecordedInstanceIsLive(process, processidentity.OSProbe{}) {
		t.Fatal("started child was not live")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	if processidentity.RecordedInstanceIsLive(process, processidentity.OSProbe{}) {
		t.Fatal("ended child was live")
	}
}
