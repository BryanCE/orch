package processidentity_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"os"
	"os/exec"
	"strconv"
	"testing"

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
	if os.Getenv("ORCH_PROCESS_IDENTITY_CHILD") == "1" {
		select {}
	}
	child := exec.Command(os.Args[0], "-test.run=^TestRecordedInstanceIsLiveChild$")
	child.Env = append(os.Environ(), "ORCH_PROCESS_IDENTITY_CHILD=1")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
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
