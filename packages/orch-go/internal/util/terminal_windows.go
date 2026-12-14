package util

import "os"

// IsTerminal reports whether a file is a terminal: on Windows, a character device.
func IsTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
