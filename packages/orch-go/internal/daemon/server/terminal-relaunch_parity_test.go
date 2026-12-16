package server_test

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// keysTaken is an agent input that keeps the keys it was sent.
type keysTaken struct{ keys [][]string }

func (*keysTaken) Shell() types.ShellDialect { return types.ShellDialectPosix }
func (*keysTaken) Submit(context.Context, types.PlacedHandle, string) error {
	return nil
}
func (k *keysTaken) SendKeys(_ context.Context, _ types.PlacedHandle, keys []string) error {
	k.keys = append(k.keys, keys)
	return nil
}
func (*keysTaken) Focus(context.Context, types.PlacedHandle) error { return nil }
