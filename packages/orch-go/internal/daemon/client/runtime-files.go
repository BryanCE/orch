// Package client resolves the daemon's runtime file paths.
package client

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// DaemonDiscoveryFiles returns the machine-wide daemon registration path.
func DaemonDiscoveryFiles(getenv func(string) string, hostOS string, tempDir, home string) types.DaemonDiscoveryFiles {
	root := getenv("ORCH_DAEMON_DISCOVERY_DIR")
	if root == "" {
		root = getenv("XDG_RUNTIME_DIR")
	}
	if root == "" && hostOS == "windows" {
		root = getenv("LOCALAPPDATA")
	}
	if root == "" {
		if tempDir == "" {
			tempDir = os.TempDir()
		}
		if home == "" {
			home = shared.HomeDir(getenv)
		}
		safeHome := strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_.-", r) {
				return r
			}
			return '_'
		}, home)
		root = filepath.Join(tempDir, "orchd-"+safeHome)
	}
	return types.DaemonDiscoveryFiles{Registration: filepath.Join(root, orchd.DaemonFilesRegistration)}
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

// ReadPortPath returns the valid TCP port in a port file, or nil when unavailable or invalid.
func ReadPortPath(file string) *int64 {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	value := strings.TrimSpace(string(data))
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number || number < 1 || number > 65535 {
		return nil
	}
	port := int64(number)
	return &port
}
