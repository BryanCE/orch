package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func testHostIdentity() orchd.HostIdentity {
	return orchd.HostIdentity{Id: "host-a", Name: "local", Os: orchd.HostOsLinux}
}
