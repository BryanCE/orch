package util

import "os"

// LinkOrCopy links dest to src, or copies src there when the OS refuses the link: Windows refuses a symlink
// to an account without Developer Mode. It says whether it copied.
func LinkOrCopy(src, dest string) (copied bool, err error) {
	if err := os.Symlink(src, dest); err == nil {
		return false, nil
	}
	return true, CopyTree(src, dest)
}
