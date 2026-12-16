package util

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// LinkDir makes link a link to the directory target. Windows links a directory without elevation only as
// a junction, which mklink makes.
func LinkDir(target, link string) error {
	if runtime.GOOS != "windows" {
		return os.Symlink(target, link)
	}
	if printed, err := exec.Command("cmd", "/d", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		return fmt.Errorf("link %s to %s: %w: %s", link, target, err, printed)
	}
	return nil
}
