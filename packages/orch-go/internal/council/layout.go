package council

import (
	"path/filepath"
)

// RoundFilePath is the file a member writes for one round.
func RoundFilePath(council, member string, round int) string {
	return filepath.Join(council, member, roundFileName(round))
}
