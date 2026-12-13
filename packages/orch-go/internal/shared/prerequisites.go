// Package shared contains helpers shared by the CLI and orchd.
package shared

import "fmt"

// HostOs names an operating system supported by orch.
type HostOs string

// AcpRole provides the binding's executable and arguments.
type AcpRole interface {
	Argv(opts map[string]any) []string
}

// AgentAdapter declares an adapter's binding.
type AgentAdapter struct {
	ID  string  `json:"id"`
	Acp AcpRole `json:"-"`
}

// InstallCommands contains one command per host OS.
type InstallCommands struct {
	Linux   *string `json:"linux,omitempty"`
	Darwin  *string `json:"darwin,omitempty"`
	Windows *string `json:"windows,omitempty"`
}

// Prerequisite declares installation needs.
type Prerequisite struct {
	Install *struct {
		Linux   *string `json:"linux,omitempty"`
		Darwin  *string `json:"darwin,omitempty"`
		Windows *string `json:"windows,omitempty"`
	} `json:"install,omitempty"`
}

// BindingPrerequisites returns each declared binding executable once.
func BindingPrerequisites(adapters []AgentAdapter) ([]struct {
	Command string  `json:"command"`
	Acp     AcpRole `json:"-"`
}, error) {
	seen := map[string]bool{}
	result := make([]struct {
		Command string  `json:"command"`
		Acp     AcpRole `json:"-"`
	}, 0)
	for _, adapter := range adapters {
		if adapter.Acp == nil {
			continue
		}
		argv := adapter.Acp.Argv(map[string]any{})
		if len(argv) == 0 || argv[0] == "" {
			return nil, fmt.Errorf("%s declares an empty binding argv", adapter.ID)
		}
		if !seen[argv[0]] {
			seen[argv[0]] = true
			result = append(result, struct {
				Command string  `json:"command"`
				Acp     AcpRole `json:"-"`
			}{argv[0], adapter.Acp})
		}
	}
	return result, nil
}

// Posix builds install commands for Linux and macOS.
func Posix(command string) InstallCommands { return InstallCommands{Linux: &command, Darwin: &command} }

// Everywhere builds install commands for every supported host OS.
func Everywhere(command string) InstallCommands {
	return InstallCommands{Linux: &command, Darwin: &command, Windows: &command}
}

// Prerequisites are tools orch itself needs, or that a provider names in its needs.
var Prerequisites = map[string]Prerequisite{"bun": {Install: &struct {
	Linux   *string `json:"linux,omitempty"`
	Darwin  *string `json:"darwin,omitempty"`
	Windows *string `json:"windows,omitempty"`
}{ptr("curl -fsSL https://bun.sh/install | bash"), ptr("curl -fsSL https://bun.sh/install | bash"), ptr("irm bun.sh/install.ps1 | iex")}}, "notify-send": {Install: &struct {
	Linux   *string `json:"linux,omitempty"`
	Darwin  *string `json:"darwin,omitempty"`
	Windows *string `json:"windows,omitempty"`
}{ptr("sudo apt install libnotify-bin"), nil, nil}}}

func ptr(value string) *string { return &value }

// InstallCommand returns the install command for this host, except on NixOS.
func InstallCommand(entry *Prerequisite, nixos bool, os HostOs) *string {
	if nixos || entry == nil || entry.Install == nil {
		return nil
	}
	var command *string
	switch os {
	case "linux":
		command = entry.Install.Linux
	case "darwin":
		command = entry.Install.Darwin
	case "windows":
		command = entry.Install.Windows
	}
	return command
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
