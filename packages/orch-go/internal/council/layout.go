package council

import "path/filepath"

// CouncilDirectory is a council's own directory: base is the council.directory setting, taken from cwd.
func CouncilDirectory(cwd, base, name string) string {
	if filepath.IsAbs(base) {
		return filepath.Join(base, name)
	}
	return filepath.Join(cwd, base, name)
}

// MemberDirectory is the one directory a member writes in.
func MemberDirectory(council, member string) string { return filepath.Join(council, member) }

// RoundFilePath is the file a member writes for one round.
func RoundFilePath(council, member string, round int) string {
	return filepath.Join(MemberDirectory(council, member), RoundFileName(round))
}
