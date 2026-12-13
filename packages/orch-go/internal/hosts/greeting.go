package hosts

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func packageRoot() (string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate hosts package source")
	}
	for directory := filepath.Dir(source); ; directory = filepath.Dir(directory) {
		candidate := filepath.Join(directory, "packages", "orch")
		if manifest, err := util.PackageManifestAt(candidate); err == nil && manifest.Name != "" {
			return candidate, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
	}
	return "", fmt.Errorf("cannot locate packages/orch package manifest")
}

// HostGreeting reports which host and orch build answers on this side of a link.
func HostGreeting() (orchd.HostGreeting, error) {
	host, err := HostIdentity()
	if err != nil {
		return orchd.HostGreeting{}, err
	}
	root, err := packageRoot()
	if err != nil {
		return orchd.HostGreeting{}, err
	}
	manifest, err := util.PackageManifestAt(root)
	if err != nil {
		return orchd.HostGreeting{}, err
	}
	return orchd.HostGreeting{Host: host, Commit: buildstamp.BuildCommit(), Version: manifest.Version}, nil
}
