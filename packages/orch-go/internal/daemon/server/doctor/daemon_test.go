package doctor

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestCheckDaemonSocket(t *testing.T) {
	transport := "orchd.sock"
	if got := checkDaemonSocket(&transport, 42); got.Status != types.CheckStatusOk || got.Detail != "orchd pid 42 answers on orchd.sock" {
		t.Fatalf("CheckDaemonSocket(transport) = %#v", got)
	}
	if got := checkDaemonSocket(nil, 42); got.Status != types.CheckStatusFail || got.Detail != "orchd pid 42 has no socket bound; try orch daemon start" {
		t.Fatalf("CheckDaemonSocket(nil) = %#v", got)
	}
}
