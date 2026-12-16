package js

import (
	"path/filepath"
	"strings"
)

// IsAbsolute is path.isAbsolute: a path with a root. On Windows a path that starts at a separator has
// one too, on the drive of the working directory.
func IsAbsolute(path string) bool {
	return filepath.IsAbs(path) || strings.HasPrefix(path, "/") || filepath.Separator == '\\' && strings.HasPrefix(path, `\`)
}

// ResolvePath is path.resolve: the segments joined from the last absolute one, made absolute against the
// working directory, and cleaned.
func ResolvePath(segments ...string) string {
	start := 0
	for index := len(segments) - 1; index >= 0; index-- {
		if IsAbsolute(segments[index]) {
			start = index
			break
		}
	}
	joined := filepath.Join(segments[start:]...)
	if absolute, err := filepath.Abs(joined); err == nil {
		return absolute
	}
	return joined
}
