//go:build !windows

package util

import "errors"

// renamePosix exists only on Windows; ReplaceFile calls os.Rename everywhere else.
func renamePosix(string, string) error { return errors.ErrUnsupported }
