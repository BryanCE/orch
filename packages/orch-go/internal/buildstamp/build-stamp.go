// Package buildstamp provides the packaged build's commit stamp.
package buildstamp

import (
	"regexp"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// buildCommitSlot is the text the build replaces in the bundle.
const buildCommitSlot = "@ORCH_BUILD_COMMIT@"

var commitPattern = regexp.MustCompile(`^[0-9a-f]+$`)

// PackageName is the published name of the orch package this binary was built from. The build sets
// it through -ldflags -X; an empty value means the binary was built without the stamp.
var PackageName string

// PackageVersion is the published version of the orch package this binary was built from. The build
// sets it through -ldflags -X; an empty value means the binary was built without the stamp.
var PackageVersion string

// BuildCommit returns the commit this build was made from; nil when orch runs from source or the build had none.
func BuildCommit() orchd.Optional[string] {
	if !commitPattern.MatchString(buildCommitSlot) {
		return orchd.Optional[string]{}
	}
	return orchd.Some(buildCommitSlot)
}
