// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// BindingPrerequisites returns each declared binding executable once.
func BindingPrerequisites(adapters []types.AgentAdapter) ([]struct {
	Command string
	Acp     types.AcpRole
}, error) {
	seen := map[string]bool{}
	result := make([]struct {
		Command string
		Acp     types.AcpRole
	}, 0)
	for _, adapter := range adapters {
		if adapter.Acp == nil {
			continue
		}
		argv := adapter.Acp.Argv(types.SpawnOpts{})
		if len(argv) == 0 || argv[0] == "" {
			return nil, fmt.Errorf("%s declares an empty binding argv", adapter.Id)
		}
		if !seen[argv[0]] {
			seen[argv[0]] = true
			result = append(result, struct {
				Command string
				Acp     types.AcpRole
			}{argv[0], adapter.Acp})
		}
	}
	return result, nil
}

// posix builds install commands for Linux and macOS.
func posix(command string) types.InstallCommands {
	install := everywhere(command)
	delete(install, types.HostOsWindows)
	return install
}

// everywhere builds install commands for every supported host OS.
func everywhere(command string) types.InstallCommands {
	return types.InstallCommands{types.HostOsLinux: command, types.HostOsDarwin: command, types.HostOsWindows: command}
}

func bunInstall() *types.InstallCommands {
	install := posix("curl -fsSL https://bun.sh/install | bash")
	install[types.HostOsWindows] = "irm bun.sh/install.ps1 | iex"
	return &install
}

// Prerequisite returns the install information for an orch-owned prerequisite.
func Prerequisite(name string) (types.Prerequisite, bool) {
	switch name {
	case "bun":
		return types.Prerequisite{Install: bunInstall()}, true
	case "notify-send":
		install := everywhere("sudo apt install libnotify-bin")
		delete(install, types.HostOsDarwin)
		delete(install, types.HostOsWindows)
		return types.Prerequisite{Install: &install}, true
	default:
		return types.Prerequisite{}, false
	}
}

// InstallCommand returns the install command for this host, except on NixOS.
func InstallCommand(entry *types.Prerequisite, nixos bool, os types.HostOs) *string {
	if nixos || entry == nil || entry.Install == nil {
		return nil
	}
	command, ok := (*entry.Install)[os]
	if !ok {
		return nil
	}
	return &command
}

// RepickCommand builds the command that re-picks a harness's default and allowlist.
func RepickCommand(harnessID types.AdapterId) string {
	return "orch settings models --harness=" + string(harnessID)
}

// SignedOutFix builds the fix orch offers a harness that enumerates nothing.
func SignedOutFix(harnessID types.AdapterId, signIn orchd.Optional[string]) string {
	first := fmt.Sprintf("finish setting up your %s install", harnessID)
	if signIn.Set && signIn.Value != "" {
		first = fmt.Sprintf("sign %s in (%s)", harnessID, signIn.Value)
	}
	return first + ", then run: " + RepickCommand(harnessID)
}
