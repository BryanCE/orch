package headless

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type HeadlessBackend = headlessBackend

var HeadlessLogKey = headlessLogKey
var HeadlessPid = headlessPid
var HeadlessPidOfRecorded = headlessPidOfRecorded
var MakeHeadlessHandle = makeHeadlessHandle
var ParseHeadlessHandle = parseHeadlessHandle
var SafeKey = safeKey

// Launch starts one headless agent the way the backend's spawn does.
func (b *headlessBackend) Launch(ctx context.Context, adapter types.AgentAdapter, opts types.BackendSpawnOpts) (launchedHeadless, error) {
	return b.launch(ctx, adapter, opts)
}

// Handle is the handle of the launched agent.
func (l launchedHeadless) Handle() types.HeadlessHandle { return l.handle }

// Process is the local process of the launched agent.
func (l launchedHeadless) Process() types.LocalProcess { return l.process }
