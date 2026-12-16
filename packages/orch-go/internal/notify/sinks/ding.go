package sinks

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

type soundTier struct {
	bin            string
	args           func(string) []string
	needsSoundFile bool
}
type soundHost struct {
	tiers            []soundTier
	sound, ttyDevice string
}

func tiersFor(osName orchd.HostOs) soundHost {
	powershell := soundTier{bin: "powershell.exe", needsSoundFile: false, args: func(sound string) []string {
		command := "[System.Media.SystemSounds]::Asterisk.Play(); Start-Sleep -Milliseconds 500"
		if sound != "" {
			command = "(New-Object Media.SoundPlayer '" + strings.ReplaceAll(sound, "'", "''") + "').PlaySync()"
		}
		return []string{"-NoProfile", "-Command", command}
	}}
	switch osName {
	case orchd.HostOsLinux:
		return soundHost{tiers: []soundTier{{"paplay", func(sound string) []string { return []string{sound} }, true}, {"canberra-gtk-play", func(string) []string { return []string{"-i", "complete"} }, false}, powershell}, sound: "/usr/share/sounds/freedesktop/stereo/complete.oga", ttyDevice: "/dev/tty"}
	case orchd.HostOsDarwin:
		return soundHost{tiers: []soundTier{{"afplay", func(sound string) []string { return []string{sound} }, true}}, sound: "/System/Library/Sounds/Glass.aiff", ttyDevice: "/dev/tty"}
	case orchd.HostOsWindows:
		return soundHost{tiers: []soundTier{powershell}, ttyDevice: "CONOUT$"}
	}
	return soundHost{tiers: []soundTier{powershell}, ttyDevice: "CONOUT$"}
}

// SoundTierBinaries returns the sound players this host would use, in the order they are tried.
func SoundTierBinaries() []string {
	current := tiersFor(host.HostOsCurrent())
	result := make([]string, 0, len(current.tiers))
	for _, tier := range current.tiers {
		result = append(result, tier.bin)
	}
	return result
}

// SoundAvailable reports whether this host has a real sound player.
func SoundAvailable(getenv func(string) string) bool {
	return slices.ContainsFunc(SoundTierBinaries(), func(bin string) bool {
		return util.BinaryOnPath(getenv, bin, string(host.HostOsCurrent()))
	})
}

// PlayDing makes one notification sound, using the first available tier and falling back to the terminal bell.
// The error is the bell's, when no tier played and the bell could not ring.
func PlayDing(ctx context.Context, getenv func(string) string, exists func(string) bool, run func(context.Context, string, ...string) ([]byte, error), bell func(string) error) (bool, error) {
	current := tiersFor(host.HostOsCurrent())
	sound := getenv("ORCH_DING_SOUND")
	if sound == "" {
		sound = current.sound
	}
	if sound != "" && !exists(sound) {
		sound = ""
	}
	for _, tier := range current.tiers {
		if tier.needsSoundFile && sound == "" {
			continue
		}
		if !util.BinaryOnPath(getenv, tier.bin, string(host.HostOsCurrent())) {
			continue
		}
		if _, err := run(ctx, tier.bin, tier.args(sound)...); err == nil {
			return true, nil
		}
	}
	return false, bell(current.ttyDevice)
}

// ExecSoundRunner runs a sound player without forwarding its output.
func ExecSoundRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Stdout = nil
	command.Stderr = nil
	return command.Output()
}

// ExistingSoundFile reports whether the named sound file exists.
func ExistingSoundFile(path string) bool { _, err := os.Stat(path); return err == nil }
