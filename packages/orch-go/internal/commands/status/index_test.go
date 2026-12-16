package status

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestShouldShowNoRows(t *testing.T) {
	if !shouldShowNoRows(statusOptions{All: true}, nil, orchd.Optional[string]{}) {
		t.Fatal("no rows always shows the no-rows message")
	}
	agent := orchd.Some("ann")
	if !shouldShowNoRows(statusOptions{Agent: agent}, nil, orchd.Optional[string]{}) {
		t.Fatal("a named agent with no rows shows the no-rows message")
	}
	if shouldShowNoRows(statusOptions{All: true}, []statusRow{{}}, orchd.Optional[string]{}) {
		t.Fatal("--all with rows shows the table")
	}
	if shouldShowNoRows(statusOptions{Agent: agent}, []statusRow{{}}, orchd.Optional[string]{}) {
		t.Fatal("a named agent with rows shows the table")
	}
}
