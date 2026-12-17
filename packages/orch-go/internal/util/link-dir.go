package util

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/BryanCE/orch/packages/orch-go/internal/run"
)

// LinkDir makes link a link to the directory target. Windows links a directory without elevation only as
// a junction, which mklink makes.
func LinkDir(runner run.Runner, target, link string) error {
	if runtime.GOOS != "windows" {
		return os.Symlink(target, link)
	}
	if printed, err := runner(context.Background(), run.Command{Name: "cmd", Args: []string{"/d", "/c", "mklink", "/J", link, target}}); err != nil {
		return fmt.Errorf("link %s to %s: %w: %s", link, target, err, printed)
	}
	return nil
}
