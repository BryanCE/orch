// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript
// file: this one is packages/orch/src/types/screen.ts.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ScreenHolder is the terminal holder needed by a screen viewer.
type ScreenHolder interface {
	Has(key string) bool
	Snapshot(key string) []orchd.ScreenChunk
	Subscribe(key string, listener func(chunk orchd.ScreenChunk)) func()
	Write(key string, data string)
	Resize(key string, cols int64, rows int64)
}

// ScreenSource describes where one attached screen comes from.
type ScreenSource interface {
	Input(data string) <-chan error
	Resize(cols int64, rows int64) <-chan error
	Refresh()
	Release()
}

// ScreenConnection manages the screens attached to one connection.
type ScreenConnection interface {
	Open(key string, source ScreenSource, queueBytes int64)
	Push(key string, chunk orchd.ScreenChunk)
	Source(key string) (ScreenSource, error)
	Attached(key string) bool
	Close(key string)
	CloseAll()
}
