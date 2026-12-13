package pty

import (
	"context"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// spawn has no Windows implementation yet: the Windows pseudo-console is not ported.
func spawn(context.Context, types.PtySpawnRequest) (types.PtyProcess, error) {
	return nil, errors.New("orch: this build holds agent terminals on Linux and macOS only; on Windows run orchd under WSL")
}
