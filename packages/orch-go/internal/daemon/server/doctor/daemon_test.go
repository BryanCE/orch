package doctor_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckDaemonSocket(t *testing.T) {
	transport := "orchd.sock"
	if got := doctor.CheckDaemonSocket(orchd.Some(transport), 42); got.Status != types.CheckStatusOk || got.Detail != "orchd pid 42 answers on orchd.sock" {
		t.Fatalf("CheckDaemonSocket(transport) = %#v", got)
	}
	if got := doctor.CheckDaemonSocket(orchd.Optional[string]{}, 42); got.Status != types.CheckStatusFail || got.Detail != "orchd pid 42 has no socket bound; try orch daemon start" {
		t.Fatalf("CheckDaemonSocket(nil) = %#v", got)
	}
}
