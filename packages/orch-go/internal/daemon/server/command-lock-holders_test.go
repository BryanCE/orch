package server

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/localprocess"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestHolderIsDeadTellsALiveHolderFromAGoneOne(t *testing.T) {
	own, err := localprocess.OwnProcess(processidentity.ProcessStartToken)
	if err != nil {
		t.Fatal(err)
	}
	live, err := HolderIsDead(nil, store.CommandLockRow{HostID: string(own.Host), Pid: int64(os.Getpid()), StartToken: own.StartToken})
	if err != nil {
		t.Fatal(err)
	}
	if live {
		t.Fatal("this test process is reported dead")
	}
	gone := "gone"
	dead, err := HolderIsDead(nil, store.CommandLockRow{HostID: string(own.Host), Pid: 999_999, StartToken: &gone})
	if err != nil {
		t.Fatal(err)
	}
	if !dead {
		t.Fatal("a process that is gone is reported alive")
	}
}
