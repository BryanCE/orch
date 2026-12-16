package status_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestShouldShowNoRows(t *testing.T) {
	if !status.ShouldShowNoRows(status.StatusOptions{All: true}, nil, orchd.Optional[string]{}) {
		t.Fatal("no rows always shows the no-rows message")
	}
	agent := orchd.Some("ann")
	if !status.ShouldShowNoRows(status.StatusOptions{Agent: agent}, nil, orchd.Optional[string]{}) {
		t.Fatal("a named agent with no rows shows the no-rows message")
	}
	if status.ShouldShowNoRows(status.StatusOptions{All: true}, []status.StatusRow{{}}, orchd.Optional[string]{}) {
		t.Fatal("--all with rows shows the table")
	}
	if status.ShouldShowNoRows(status.StatusOptions{Agent: agent}, []status.StatusRow{{}}, orchd.Optional[string]{}) {
		t.Fatal("a named agent with rows shows the table")
	}
}
