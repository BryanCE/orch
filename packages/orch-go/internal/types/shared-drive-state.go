// Package types holds types imported from another TypeScript directory.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// driveState is who drives an agent right now, as readers are told it.
type driveState = orchd.DriveState
