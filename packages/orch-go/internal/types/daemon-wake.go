// Package types holds types imported from another TypeScript directory.
package types

import "context"

// wakeSignal is a broadcast wake for parked waiters.
type wakeSignal interface {
	Wake()
	Next(ctx context.Context, timeoutMs int64) error
}
