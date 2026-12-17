package server_test

import (
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
)

func TestHolderIsDeadTellsALiveHolderFromAGoneOne(t *testing.T) {
	own, err := processidentity.HostedPid(t.Context(), hoststest.Here(t), int64(os.Getpid()))
	if err != nil {
		t.Fatal(err)
	}
	live, err := server.HolderIsDead(t.Context(), processplace.NewLiveness(hoststest.Here(t), processidentity.OSProbe{}, nil), nil, store.CommandLockRow{HostID: own.Host, Pid: int64(os.Getpid()), StartToken: own.StartToken})
	if err != nil {
		t.Fatal(err)
	}
	if live {
		t.Fatal("this test process is reported dead")
	}
	gone := "gone"
	dead, err := server.HolderIsDead(t.Context(), processplace.NewLiveness(hoststest.Here(t), processidentity.OSProbe{}, nil), nil, store.CommandLockRow{HostID: own.Host, Pid: 999_999, StartToken: orchd.Some(gone)})
	if err != nil {
		t.Fatal(err)
	}
	if !dead {
		t.Fatal("a process that is gone is reported alive")
	}
}
