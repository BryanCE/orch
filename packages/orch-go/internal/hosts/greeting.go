package hosts

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// HostGreeting reports which host and orch build answers on this side of a link.
func HostGreeting(thisHost Here) (orchd.HostGreeting, error) {
	host, err := thisHost.Identity()
	if err != nil {
		return orchd.HostGreeting{}, err
	}
	manifest, err := util.PackageManifestAt()
	if err != nil {
		return orchd.HostGreeting{}, err
	}
	return orchd.HostGreeting{Host: host, Commit: buildstamp.BuildCommit(), Version: manifest.Version}, nil
}
