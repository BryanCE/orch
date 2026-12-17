// Package hosts identifies this machine and the OS-visible hosts on its box.
package hosts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const hostIDHexLength = 32

var machineGuidPattern = regexp.MustCompile(`MachineGuid[` + js.SpaceClass + `]+REG_SZ[` + js.SpaceClass + `]+([^` + js.SpaceClass + `]+)`)
var platformUUIDPattern = regexp.MustCompile(`"IOPlatformUUID"[` + js.SpaceClass + `]*=[` + js.SpaceClass + `]*"([^"]+)"`)

func linuxMachineID(paths []string) string {
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil && js.Trim(string(data)) != "" {
			return js.Trim(string(data))
		}
	}
	return ""
}

func commandMachineID(ctx context.Context, runner run.Runner, command string, args []string, pattern *regexp.Regexp) (string, error) {
	output, err := runner(ctx, run.Command{Name: command, Args: args})
	if err != nil {
		return "", err
	}
	match := pattern.FindStringSubmatch(string(output))
	if len(match) < 2 {
		return "", nil
	}
	return match[1], nil
}

func windowsMachineID(ctx context.Context, runner run.Runner, command string) (string, error) {
	return commandMachineID(ctx, runner, command, []string{"query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid"}, machineGuidPattern)
}

func publishedHostID(machine string) orchd.HostId {
	sum := sha256.Sum256([]byte("orch-host:" + machine))
	return orchd.HostId(hex.EncodeToString(sum[:])[:hostIDHexLength])
}

func machineID(ctx context.Context, runner run.Runner, osType types.HostOs) (string, error) {
	switch osType {
	case types.HostOsLinux:
		paths := []string{"/etc/machine-id", "/var/lib/dbus/machine-id"}
		id := linuxMachineID(paths)
		if id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: %s are missing or empty. Run systemd-machine-id-setup.", strings.Join(paths, " and "))
		}
		return id, nil
	case types.HostOsWindows:
		id, err := windowsMachineID(ctx, runner, "reg")
		if err != nil || id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: the windows machine id is unreadable.")
		}
		return id, nil
	case types.HostOsDarwin:
		id, err := commandMachineID(ctx, runner, "ioreg", []string{"-rd1", "-c", "IOPlatformExpertDevice"}, platformUUIDPattern)
		if err != nil || id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: the darwin machine id is unreadable.")
		}
		return id, nil
	default:
		return "", fmt.Errorf("unsupported host OS %s", osType)
	}
}

func isWsl(getenv func(string) string) bool {
	if getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	data, err := os.ReadFile("/proc/version")
	return err == nil && regexp.MustCompile(`(?i)microsoft|wsl`).MatchString(string(data))
}

// Here is this process's host and the hosts its OS answers for. A root builds it once with Remember.
type Here struct {
	identity func() (orchd.HostIdentity, error)
	box      func() ([]orchd.HostId, error)
}

// Remember is the Here that reads the machine on its first call and answers that read after.
func Remember(ctx context.Context, getenv func(string) string, hostname func() (string, error), runner run.Runner) Here {
	identity := sync.OnceValues(func() (orchd.HostIdentity, error) { return identify(ctx, getenv, hostname, runner) })
	box := sync.OnceValues(func() ([]orchd.HostId, error) { return boxHostIDs(ctx, identity, getenv, runner) })
	return Here{identity: identity, box: box}
}

// Identity is this process's host.
func (h Here) Identity() (orchd.HostIdentity, error) { return h.identity() }

// BoxIDs is every host whose processes the OS here answers for.
func (h Here) BoxIDs() ([]orchd.HostId, error) { return h.box() }

// identify reads this process's host. Its id is hashed so the raw machine id never leaves the box.
func identify(ctx context.Context, getenv func(string) string, hostname func() (string, error), runner run.Runner) (orchd.HostIdentity, error) {
	var osType types.HostOs
	switch runtime.GOOS {
	case "windows":
		osType = types.HostOsWindows
	case "darwin":
		osType = types.HostOsDarwin
	case "linux":
		osType = types.HostOsLinux
	default:
		return orchd.HostIdentity{}, fmt.Errorf("unsupported host OS %s", runtime.GOOS)
	}
	machine, err := machineID(ctx, runner, osType)
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	name, err := hostname()
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	if isWsl(getenv) {
		name += "-wsl"
	}
	return orchd.HostIdentity{Id: publishedHostID(machine), Name: name, Os: osType}, nil
}

func boxHostIDs(ctx context.Context, here func() (orchd.HostIdentity, error), getenv func(string) string, runner run.Runner) ([]orchd.HostId, error) {
	identity, err := here()
	if err != nil {
		return nil, err
	}
	ids := []orchd.HostId{identity.Id}
	if isWsl(getenv) {
		if windows, err := windowsMachineID(ctx, runner, "reg.exe"); err == nil && windows != "" {
			ids = append(ids, publishedHostID(windows))
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}
