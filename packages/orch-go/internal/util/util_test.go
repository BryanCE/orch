package util_test

import (
	"regexp"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
)

// stampPackage sets the build stamp for one test and restores the previous stamp when the test ends.
func stampPackage(t *testing.T, name, version string) {
	t.Helper()
	previousName, previousVersion := buildstamp.PackageName, buildstamp.PackageVersion
	t.Cleanup(func() {
		buildstamp.PackageName, buildstamp.PackageVersion = previousName, previousVersion
	})
	buildstamp.PackageName, buildstamp.PackageVersion = name, version
}

func TestPackageManifestAtReturnsTheStampedIdentity(t *testing.T) {
	stampPackage(t, "@bryance/orch", "1.2.3")
	manifest, err := util.PackageManifestAt()
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "@bryance/orch" || manifest.Version != "1.2.3" {
		t.Fatalf("manifest = %+v", manifest)
	}
}

func TestPackageManifestAtErrorsWhenUnstamped(t *testing.T) {
	stampPackage(t, "", "1.2.3")
	if _, err := util.PackageManifestAt(); err == nil || err.Error() != "the binary was built without -ldflags -X for buildstamp.PackageName" {
		t.Fatalf("missing name stamp: err = %v", err)
	}

	stampPackage(t, "@bryance/orch", "")
	if _, err := util.PackageManifestAt(); err == nil || err.Error() != "the binary was built without -ldflags -X for buildstamp.PackageVersion" {
		t.Fatalf("missing version stamp: err = %v", err)
	}
}

// utilAnswers maps each TypeScript function the parity script calls to the Go answer for one call.

// binaryPathAnswer is BinaryPath's answer as TypeScript gives it: the path, or null when none is found.

func TestRandomUUIDIsAFreshVersion4UUID(t *testing.T) {
	version4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, second := util.RandomUUID(), util.RandomUUID()
	if !version4.MatchString(first) || !version4.MatchString(second) {
		t.Fatalf("RandomUUID() = %q, %q; want version 4 UUIDs", first, second)
	}
	if first == second {
		t.Fatalf("RandomUUID() gave %q twice", first)
	}
}

func TestStringSetHoldsEachValueOnce(t *testing.T) {
	set := util.StringSet([]string{"a", "b", "a"})
	if len(set) != 2 {
		t.Fatalf("StringSet = %v, want two members", set)
	}
	if _, ok := set["b"]; !ok {
		t.Fatalf("StringSet = %v, want b as a member", set)
	}
}
