package hosts

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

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

// RemoteOrch is orch started on a host over ssh, with its three pipes held here.
type RemoteOrch struct {
	// Command is the started ssh process.
	Command *exec.Cmd
	// Stdin takes what this side sends to the far orch.
	Stdin *os.File
	// Stdout carries what the far orch prints.
	Stdout *os.File
	// Stderr carries what ssh and the far orch write to standard error.
	Stderr *os.File
}

// SpawnRemoteOrch starts `orch <args>` on a host with stdin, stdout and stderr piped back here.
func SpawnRemoteOrch(orchDir types.OrchDir, host HostSettings, links LinkSshSettings, args []string) (*RemoteOrch, error) {
	argv, err := SshArgv(orchDir, host, links, args)
	if err != nil {
		return nil, err
	}
	command := exec.Command(links.SshCommand, argv...)
	stdinRead, stdinWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	stdoutRead, stdoutWrite, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close())
	}
	stderrRead, stderrWrite, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close(), stdoutRead.Close(), stdoutWrite.Close())
	}
	command.Stdin = stdinRead
	command.Stdout = stdoutWrite
	command.Stderr = stderrWrite
	if err := command.Start(); err != nil {
		return nil, errors.Join(err, stdinRead.Close(), stdinWrite.Close(), stdoutRead.Close(), stdoutWrite.Close(), stderrRead.Close(), stderrWrite.Close())
	}
	// The child holds its own ends now; the parent keeps the ends it reads and writes.
	if err := errors.Join(stdinRead.Close(), stdoutWrite.Close(), stderrWrite.Close()); err != nil {
		return nil, errors.Join(err, command.Process.Kill(), stdinWrite.Close(), stdoutRead.Close(), stderrRead.Close())
	}
	return &RemoteOrch{Command: command, Stdin: stdinWrite, Stdout: stdoutRead, Stderr: stderrRead}, nil
}
