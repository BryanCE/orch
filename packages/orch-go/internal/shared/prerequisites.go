// Package shared contains helpers shared by the CLI and orchd.
package shared

import (
	"fmt"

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

// Posix builds install commands for Linux and macOS.
func Posix(command string) types.InstallCommands {
	return types.InstallCommands{types.HostOsLinux: command, types.HostOsDarwin: command, types.HostOsWindows: ""}
}

// Everywhere builds install commands for every supported host OS.
func Everywhere(command string) types.InstallCommands {
	return types.InstallCommands{types.HostOsLinux: command, types.HostOsDarwin: command, types.HostOsWindows: command}
}

func bunInstall() *types.InstallCommands {
	install := Posix("curl -fsSL https://bun.sh/install | bash")
	install[types.HostOsWindows] = "irm bun.sh/install.ps1 | iex"
	return &install
}

// Prerequisite returns the install information for an orch-owned prerequisite.
func Prerequisite(name string) (types.Prerequisite, bool) {
	switch name {
	case "bun":
		return types.Prerequisite{Install: bunInstall()}, true
	case "notify-send":
		return types.Prerequisite{Install: &types.InstallCommands{types.HostOsLinux: "sudo apt install libnotify-bin", types.HostOsDarwin: "", types.HostOsWindows: ""}}, true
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
func RepickCommand(harnessID string) string { return "orch settings models --harness=" + harnessID }

// SignedOutFix builds the fix orch offers a harness that enumerates nothing.
func SignedOutFix(harnessID string, signIn *string) string {
	first := fmt.Sprintf("finish setting up your %s install", harnessID)
	if signIn != nil && *signIn != "" {
		first = fmt.Sprintf("sign %s in (%s)", harnessID, *signIn)
	}
	return first + ", then run: " + RepickCommand(harnessID)
}
