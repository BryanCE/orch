package status

import "testing"

func TestShouldShowNoRows(t *testing.T) {
	if !shouldShowNoRows(statusOptions{All: true}, nil, nil) {
		t.Fatal("no rows always shows the no-rows message")
	}
	agent := "ann"
	if !shouldShowNoRows(statusOptions{Agent: &agent}, nil, nil) {
		t.Fatal("a named agent with no rows shows the no-rows message")
	}
	if shouldShowNoRows(statusOptions{All: true}, []statusRow{{}}, nil) {
		t.Fatal("--all with rows shows the table")
	}
	if shouldShowNoRows(statusOptions{Agent: &agent}, []statusRow{{}}, nil) {
		t.Fatal("a named agent with rows shows the table")
	}
}
