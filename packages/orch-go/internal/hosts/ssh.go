package hosts

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const LoginShellSlot = "@LOGIN_SHELL@"

var farWordPattern = regexp.MustCompile(`^[\w-]+$`)
var cmdSyntaxPattern = regexp.MustCompile(`["%&|<>^]`)

// HostSettings holds the SSH destination and optional remote shell configuration.
type HostSettings struct {
	Dest    string           `json:"dest"`
	Port    *int64           `json:"port,omitempty"`
	Shell   *types.HostShell `json:"shell,omitempty"`
	OrchDir *string          `json:"orch_dir,omitempty"`
}

// LinkSshSettings holds the settings used to connect to a host.
type LinkSshSettings struct {
	SshCommand         string `json:"ssh_command"`
	ConnectTimeoutS    int64  `json:"connect_timeout_s"`
	KeepaliveIntervalS int64  `json:"keepalive_interval_s"`
	KeepaliveCount     int64  `json:"keepalive_count"`
}

func farWords(args []string) (string, error) {
	for _, arg := range args {
		if !farWordPattern.MatchString(arg) {
			return "", fmt.Errorf("a far command is plain words; %q is not one", arg)
		}
	}
	return strings.Join(args, " "), nil
}

// RemoteOrchCommand builds the command that runs orch on a host.
func RemoteOrchCommand(host HostSettings, args []string) (string, error) {
	words, err := farWords(args)
	if err != nil {
		return "", err
	}
	shell := types.HostShellPosix
	if host.Shell != nil {
		shell = *host.Shell
	}
	if shell == types.HostShellWindows {
		if host.OrchDir == nil {
			return "orch " + words, nil
		}
		if cmdSyntaxPattern.MatchString(*host.OrchDir) {
			return "", fmt.Errorf("orch_dir for a windows host cannot hold any of \" %% & | < > ^: %s", *host.OrchDir)
		}
		return fmt.Sprintf("cmd /d /c \"set ORCH_DIR=%s&& orch %s\"", *host.OrchDir, words), nil
	}
	env := ""
	if host.OrchDir != nil {
		env = "env ORCH_DIR=" + util.ShellQuote(*host.OrchDir) + " "
	}
	command := "exec " + env + "orch " + words
	if shell == types.HostShellWsl {
		if strings.Contains(command, `"`) {
			value := ""
			if host.OrchDir != nil {
				value = *host.OrchDir
			}
			return "", fmt.Errorf("orch_dir for a wsl host cannot hold a double quote: %s", value)
		}
		return "wsl.exe -e " + LoginShellSlot + " -lic \"" + command + "\"", nil
	}
	return LoginShellSlot + " -lic " + util.ShellQuote(command), nil
}

func sshOptions(orchDir types.OrchDir, host HostSettings, links LinkSshSettings) []string {
	files := OrchSshFiles(orchDir)
	options := []string{"-F", "none", "-i", files.Key, "-o", "IdentitiesOnly=yes", "-o", `UserKnownHostsFile="` + files.KnownHosts + `"`, "-o", "StrictHostKeyChecking=yes", "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", fmt.Sprintf("ConnectTimeout=%d", links.ConnectTimeoutS), "-o", fmt.Sprintf("ServerAliveInterval=%d", links.KeepaliveIntervalS), "-o", fmt.Sprintf("ServerAliveCountMax=%d", links.KeepaliveCount)}
	if host.Port != nil {
		options = append(options, "-p", fmt.Sprint(*host.Port))
	}
	return options
}

// SshArgv returns the arguments after the ssh binary.
func SshArgv(orchDir types.OrchDir, host HostSettings, links LinkSshSettings, args []string) ([]string, error) {
	words, err := farWords(args)
	if err != nil {
		return nil, err
	}
	argv := sshOptions(orchDir, host, links)
	return append(argv, "--", host.Dest, "orch "+words), nil
}

// SpawnRemoteOrch starts orch on a host and returns its output.
func SpawnRemoteOrch(ctx context.Context, orchDir types.OrchDir, host HostSettings, links LinkSshSettings, args []string, runner run.Runner) ([]byte, error) {
	argv, err := SshArgv(orchDir, host, links, args)
	if err != nil {
		return nil, err
	}
	return runner(ctx, run.Command{Name: links.SshCommand, Args: argv})
}
