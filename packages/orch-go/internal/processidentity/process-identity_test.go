package processidentity

import (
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
			parity.Same(t, call, PidStampedWith("ORCH_PARITY_NONEXISTENT", "value"))
		case "linuxTtyOf":
			parity.Same(t, call, LinuxTtyOf(pid))
		case "processStartToken":
			token, ok := ProcessStartToken(pid)
			if ok {
				parity.Same(t, call, token)
			} else {
				parity.Same(t, call, nil)
			}
		case "freshStartToken":
			token, ok := FreshStartToken(pid)
			if ok {
				parity.Same(t, call, token)
			} else {
				parity.Same(t, call, nil)
			}
		case "ancestorPids":
			parity.Same(t, call, AncestorPids(pid))
		case "recordedInstanceIsLive":
			parity.Same(t, call, RecordedInstanceIsLive(types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(pid), StartToken: nil}}, osProbe))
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
	process := types.LocalProcess{ProcessInstance: types.ProcessInstance{Pid: int64(child.Process.Pid), StartToken: nil}}
	if !RecordedInstanceIsLive(process, InstanceProbe{IsAlive: util.PIDAlive, StartToken: probeStartToken}) {
		t.Fatal("started child was not live")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	if RecordedInstanceIsLive(process, InstanceProbe{IsAlive: util.PIDAlive, StartToken: probeStartToken}) {
		t.Fatal("ended child was live")
	}
}
