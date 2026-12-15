// Package client resolves the daemon's runtime file paths.
package client

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DaemonDiscoveryFiles returns the machine-wide daemon registration path.
func DaemonDiscoveryFiles(getenv func(string) string, hostOS string, tempDir, home string) types.DaemonDiscoveryFiles {
	root := discoveryRoot(getenv, hostOS, tempDir, home)
	return types.DaemonDiscoveryFiles{Registration: filepath.Join(root, orchd.DaemonFilesRegistration)}
}

// discoveryRoot is the directory the registration lives in: the first env dir that is set, else a per-user temp dir.
func discoveryRoot(getenv func(string) string, hostOS string, tempDir, home string) string {
	if root := getenv("ORCH_DAEMON_DISCOVERY_DIR"); root != "" {
		return root
	}
	if root := getenv("XDG_RUNTIME_DIR"); root != "" {
		return root
	}
	if hostOS == "windows" {
		if root := getenv("LOCALAPPDATA"); root != "" {
			return root
		}
	}
	return perUserRoot(getenv, tempDir, home)
}

// perUserRoot is the temp directory named for the user's home.
func perUserRoot(getenv func(string) string, tempDir, home string) string {
	if tempDir == "" {
		tempDir = os.TempDir()
	}
	if home == "" {
		home = shared.HomeDir(getenv)
	}
	return filepath.Join(tempDir, "orchd-"+safePathPart(home))
}

// safePathPart keeps the letters, digits and "_.-" of a name, and writes every other rune as "_".
func safePathPart(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_.-", r) {
			return r
		}
		return '_'
	}, name)
}

// DaemonRuntimeFiles returns the paths owned by the daemon in one orch directory.
func DaemonRuntimeFiles(orchDir types.OrchDir) types.DaemonRuntimeFiles {
	root := string(orchDir)
	return types.DaemonRuntimeFiles{
		Lock: filepath.Join(root, orchd.DaemonFilesLock), Socket: filepath.Join(root, orchd.DaemonFilesSocket),
		Port: filepath.Join(root, orchd.DaemonFilesPort), Token: filepath.Join(root, orchd.DaemonFilesToken),
	}
}

// DaemonOwnershipFiles lists files a departed daemon must remove, excluding its log.
func DaemonOwnershipFiles(orchDir types.OrchDir) []string {
	files := DaemonRuntimeFiles(orchDir)
	return []string{files.Lock, files.Socket, files.Port, files.Token}
}

// readPortPath returns the valid TCP port in a port file, or nil when unavailable or invalid.
func readPortPath(file string) *int64 {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	value := js.Trim(string(data))
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || !js.IsInteger(number) || number < 1 || number > 65535 {
		return nil
	}
	port := int64(number)
	return &port
}
