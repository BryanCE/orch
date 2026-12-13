// Package notify formats notification remediation guidance.
package notify

import (
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NotifierRemediation explains the one-step fix for a notifier that cannot deliver on this host.
func NotifierRemediation(id string, config map[string]any, declared *string) string {
	const defaultRemediation = "fix: verify the adapter installation and configuration"
	if declared != nil && *declared != "" {
		return *declared
	}
	if id == "desktop" {
		osName := host.HostOsCurrent()
		entry := shared.Prerequisites["notify-send"]
		install := shared.InstallCommand(&entry, host.IsNixOs(osName, func(path string) bool {
			_, err := os.Stat(path)
			return err == nil
		}), types.HostOs(osName))
		if install == nil {
			return defaultRemediation
		}
		if osName == host.HostOsLinux && (os.Getenv("WSL_DISTRO_NAME") != "" || strings.Contains(strings.ToLower(osInfoRelease()), "microsoft") || strings.Contains(strings.ToLower(osInfoRelease()), "wsl")) {
			return "fix: install notify-send (`" + *install + "`) or ensure powershell.exe and wslpath are reachable"
		}
		return "fix: install notify-send (`" + *install + "`)"
	}
	if id == "sound" {
		return "fix: install a sound player this host can use (" + strings.Join(SoundTierBinaries(), " or ") + ")"
	}
	if id == "command" {
		if command, ok := config["command"].([]any); ok && len(command) > 0 {
			if value, yes := command[0].(string); yes {
				return "fix: install " + value + ", or put it on PATH"
			}
		}
		return "fix: install the command, or put it on PATH"
	}
	return defaultRemediation
}

func osInfoRelease() string {
	data, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	return string(data)
}
