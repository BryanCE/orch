package services

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// SetHost sets the host of options, for the external test.
func SetHost(v *ServicesOptions, x *types.Host) { v.host = x }
