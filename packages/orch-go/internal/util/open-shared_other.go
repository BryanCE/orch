//go:build !windows

package util

import "os"

// openShared opens path for reading.
func openShared(path string) (*os.File, error) { return os.OpenFile(path, os.O_RDONLY, 0) }
