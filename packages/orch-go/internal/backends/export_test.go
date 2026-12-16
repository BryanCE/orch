package backends

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

var IsOwnProcess = isOwnProcess

var FindFreshCacheEntry = findFreshCacheEntry

const PlexerHudMs = plexerHudMs
const PlexerListCacheMs = plexerListCacheMs

var HasPaneHandle = hasPaneHandle
var RunToolBestEffort = runToolBestEffort

func PlacedShellPid[Handle any](handle Handle, foreground func(Handle) (int64, error)) (orchd.Optional[int64], error) {
	return placedShellPid(handle, foreground)
}
