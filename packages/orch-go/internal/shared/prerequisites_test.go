package shared

import "testing"

func TestPrerequisites(t *testing.T) {
	if Posix("x").Linux == nil || Everywhere("x").Windows == nil {
		t.Fatal("install commands absent")
	}
	if got := RepickCommand("pi"); got != "orch settings models --harness=pi" {
		t.Fatal(got)
	}
	if got := SignedOutFix("pi", nil); got != "finish setting up your pi install, then run: orch settings models --harness=pi" {
		t.Fatal(got)
	}
	bunPrerequisite := Prerequisites["bun"]
	if InstallCommand(&bunPrerequisite, true, "linux") != nil {
		t.Fatal("NixOS got install")
	}
}
