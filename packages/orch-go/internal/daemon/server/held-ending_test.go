package server_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestHeldPreviousState(t *testing.T) {
	for _, test := range []struct {
		name string
		row  *orchd.AgentStatusRow
		want orchd.AgentState
	}{
		{name: "missing", want: orchd.AgentStateUnknown},
		{name: "unknown state", row: &orchd.AgentStatusRow{State: "junk"}, want: orchd.AgentStateUnknown},
		{name: "known state", row: &orchd.AgentStatusRow{State: string(orchd.AgentStateWaiting)}, want: orchd.AgentStateWaiting},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := server.HeldPreviousState(test.row); got != test.want {
				t.Fatalf("heldPreviousState() = %q, want %q", got, test.want)
			}
		})
	}
}
