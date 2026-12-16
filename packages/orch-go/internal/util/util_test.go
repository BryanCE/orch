package util_test

import (
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"os"
	"regexp"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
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

func TestParity(t *testing.T) {
	answers := utilAnswers()
	for _, call := range parity.LiveCalls(t, "scripts/parity/util.ts") {
		answer, known := answers[call.Fn]
		if !known {
			t.Errorf("unknown parity function %q", call.Fn)
			continue
		}
		parity.Same(t, call, answer(t, call))
	}
}

// utilAnswers maps each TypeScript function the parity script calls to the Go answer for one call.
func utilAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"shellQuote": func(t *testing.T, call parity.Call) any { return util.ShellQuote(parity.Arg[string](t, call, 0)) },
		"shellLine":  func(t *testing.T, call parity.Call) any { return util.ShellLine(parity.Arg[[]string](t, call, 0)) },
		"collapse":   func(t *testing.T, call parity.Call) any { return util.Collapse(parity.Arg[string](t, call, 0)) },
		"errorMessage": func(t *testing.T, call parity.Call) any {
			return errors.New(parity.Arg[string](t, call, 0)).Error()
		},
		"errnoCode": func(t *testing.T, call parity.Call) any {
			return parity.Arg[map[string]any](t, call, 0)["code"]
		},
		"definedEnv": func(t *testing.T, call parity.Call) any {
			return util.DefinedEnv(parity.Arg[map[string]*string](t, call, 0))
		},
		"optionalString": func(t *testing.T, call parity.Call) any {
			return util.OptionalString(parity.Arg[orchd.JsonValue](t, call, 0))
		},
		"countOf": func(t *testing.T, call parity.Call) any {
			return util.CountOf(parity.Arg[float64](t, call, 0), parity.Arg[string](t, call, 1))
		},
		"binaryPath": binaryPathAnswer,
		"sessionFilePath": func(t *testing.T, call parity.Call) any {
			return util.SessionFilePath(parity.ArgText(t, call, 0))
		},
	}
}

// binaryPathAnswer is BinaryPath's answer as TypeScript gives it: the path, or null when none is found.
func binaryPathAnswer(t *testing.T, call parity.Call) any {
	getenv := func(key string) string { return os.Getenv(key) }
	path, found := util.BinaryPath(getenv, parity.Arg[string](t, call, 0), runtime.GOOS)
	if !found {
		return nil
	}
	return &path
}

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
