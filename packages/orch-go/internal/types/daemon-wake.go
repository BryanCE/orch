// Package types holds types imported from another TypeScript directory.
package types

import "context"

// WakeSignal is a broadcast wake for parked waiters.
type WakeSignal interface {
	Wake()
	Next(ctx context.Context, timeoutMs int64) error
}
