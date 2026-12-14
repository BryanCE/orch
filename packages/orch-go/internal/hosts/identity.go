// Package hosts identifies this machine and the OS-visible hosts on its box.
package hosts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const hostIDHexLength = 32

var linuxMachineIDFiles = []string{"/etc/machine-id", "/var/lib/dbus/machine-id"}
var machineGuidPattern = regexp.MustCompile(`MachineGuid[` + js.SpaceClass + `]+REG_SZ[` + js.SpaceClass + `]+([^` + js.SpaceClass + `]+)`)
var platformUUIDPattern = regexp.MustCompile(`"IOPlatformUUID"[` + js.SpaceClass + `]*=[` + js.SpaceClass + `]*"([^"]+)"`)

func linuxMachineID() string {
	for _, path := range linuxMachineIDFiles {
		data, err := os.ReadFile(path)
		if err == nil && js.Trim(string(data)) != "" {
			return js.Trim(string(data))
		}
	}
	return ""
}

func commandMachineID(command string, args []string, pattern *regexp.Regexp) (string, error) {
	output, err := exec.Command(command, args...).Output()
	if err != nil {
		return "", err
	}
	match := pattern.FindStringSubmatch(string(output))
	if len(match) < 2 {
		return "", nil
	}
	return match[1], nil
}

func windowsMachineID(command string) (string, error) {
	return commandMachineID(command, []string{"query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid"}, machineGuidPattern)
}

func darwinMachineID() (string, error) {
	return commandMachineID("ioreg", []string{"-rd1", "-c", "IOPlatformExpertDevice"}, platformUUIDPattern)
}

func publishedHostID(machine string) types.HostId {
	sum := sha256.Sum256([]byte("orch-host:" + machine))
	return types.HostId(hex.EncodeToString(sum[:])[:hostIDHexLength])
}

func machineID(osType types.HostOs) (string, error) {
	switch osType {
	case types.HostOsLinux:
		id := linuxMachineID()
		if id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: %s are missing or empty. Run systemd-machine-id-setup.", strings.Join(linuxMachineIDFiles, " and "))
		}
		return id, nil
	case types.HostOsWindows:
		id, err := windowsMachineID("reg")
		if err != nil || id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: the windows machine id is unreadable.")
		}
		return id, nil
	case types.HostOsDarwin:
		id, err := darwinMachineID()
		if err != nil || id == "" {
			return "", fmt.Errorf("orch cannot tell which machine this is: the darwin machine id is unreadable.")
		}
		return id, nil
	default:
		return "", fmt.Errorf("unsupported host OS %s", osType)
	}
}

func isWsl() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	data, err := os.ReadFile("/proc/version")
	return err == nil && regexp.MustCompile(`(?i)microsoft|wsl`).MatchString(string(data))
}

// HostIdentity returns this process's host. Its id is hashed so the raw machine id never leaves the box.
func HostIdentity() (orchd.HostIdentity, error) {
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
	machine, err := machineID(osType)
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	name, err := os.Hostname()
	if err != nil {
		return orchd.HostIdentity{}, err
	}
	if isWsl() {
		name += "-wsl"
	}
	return orchd.HostIdentity{Id: string(publishedHostID(machine)), Name: name, Os: orchd.HostOs(osType)}, nil
}

// BoxHostIDs returns the hosts whose processes the OS here answers for.
func BoxHostIDs() ([]types.HostId, error) {
	identity, err := HostIdentity()
	if err != nil {
		return nil, err
	}
	ids := []types.HostId{types.HostId(identity.Id)}
	if isWsl() {
		if windows, err := windowsMachineID("reg.exe"); err == nil && windows != "" {
			ids = append(ids, publishedHostID(windows))
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}
