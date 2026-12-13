package shared

import "testing"

func TestHostAuthorize(t *testing.T) {
	if !AuthorizedIn(AuthorizedReport) {
		t.Fatal("authorization not found")
	}
	if got := ReportedOrch("orch=/old\norch=/new"); got == nil || *got != "/new" {
		t.Fatalf("orch = %v", got)
	}
}
