// Package buildstamp provides the packaged build's commit stamp.
package buildstamp

import "regexp"

// BuildCommitSlot is the text the build replaces in the bundle.
const BuildCommitSlot = "@ORCH_BUILD_COMMIT@"

var commitPattern = regexp.MustCompile(`^[0-9a-f]+$`)

// BuildCommit returns the commit this build was made from; nil when orch runs from source or the build had none.
func BuildCommit() *string {
	if !commitPattern.MatchString(BuildCommitSlot) {
		return nil
	}
	value := BuildCommitSlot
	return &value
}
