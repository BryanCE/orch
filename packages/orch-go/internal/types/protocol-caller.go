// Package types holds protocol types represented by generated orchd shapes.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// HarnessModel is one model the harness offers.
type HarnessModel = orchd.HarnessModel

// WorkerCallerContext is the header context a caller sends with work.
type WorkerCallerContext = orchd.WorkerCallerContext
