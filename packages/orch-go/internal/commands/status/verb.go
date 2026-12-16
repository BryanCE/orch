package status

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// CmdStatusVerb is the `status` verb: `--live` runs the terminal view, every other form the one-shot
// table. The split lives here so status modules never import the live view that imports them.
func CmdStatusVerb(ctx context.Context, services types.Services, args []string) error {
	options, err := parseStatusOptions(args)
	if err != nil {
		return err
	}
	if options.Live {
		return cmdStatusLive(ctx, services, options)
	}
	return cmdStatus(ctx, services, options)
}
