package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type argvRole struct {
	types.AcpRole
	argv []string
}

func (r argvRole) Argv(types.SpawnOpts) []string { return r.argv }

func TestPrerequisites(t *testing.T) {
	if _, ok := shared.Posix("x")[types.HostOsLinux]; !ok {
		t.Fatal("posix install commands absent")
	}
	if _, ok := shared.Everywhere("x")[types.HostOsWindows]; !ok {
		t.Fatal("everywhere install commands absent")
	}
	if got := shared.RepickCommand("pi"); got != "orch settings models --harness=pi" {
		t.Fatal(got)
	}
	if got := shared.SignedOutFix("pi", orchd.Optional[string]{}); got != "finish setting up your pi install, then run: orch settings models --harness=pi" {
		t.Fatal(got)
	}
	bunPrerequisite, ok := shared.Prerequisite("bun")
	if !ok {
		t.Fatal("bun prerequisite is missing")
	}
	if shared.InstallCommand(&bunPrerequisite, true, types.HostOsLinux) != nil {
		t.Fatal("NixOS got install")
	}
	if got := shared.InstallCommand(&bunPrerequisite, false, types.HostOsWindows); got == nil || *got != "irm bun.sh/install.ps1 | iex" {
		t.Fatalf("windows bun install = %v", got)
	}
	notify, ok := shared.Prerequisite("notify-send")
	if !ok {
		t.Fatal("notify-send prerequisite is missing")
	}
	if shared.InstallCommand(&notify, false, types.HostOsDarwin) != nil {
		t.Fatal("darwin got a notify-send install")
	}
	if shared.InstallCommand(nil, false, types.HostOsLinux) != nil {
		t.Fatal("a missing entry got an install")
	}
}

func TestBindingPrerequisites(t *testing.T) {
	pi := argvRole{argv: []string{"pi-acp", "--x"}}
	adapters := []types.AgentAdapter{
		{Id: "pi", Acp: pi},
		{Id: "omp", Acp: argvRole{argv: []string{"pi-acp"}}},
		{Id: "claude"},
		{Id: "codex", Acp: argvRole{argv: []string{"codex-acp"}}},
	}
	got, err := shared.BindingPrerequisites(adapters)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Command != "pi-acp" || got[1].Command != "codex-acp" {
		t.Fatalf("BindingPrerequisites() = %#v", got)
	}
	if _, err := shared.BindingPrerequisites([]types.AgentAdapter{{Id: "bad", Acp: argvRole{}}}); err == nil {
		t.Fatal("an empty argv was accepted")
	}
}
