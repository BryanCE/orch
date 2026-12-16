package parity_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// argumentName is a subtest named by its recorded arguments: t.Run(...Args...).
var argumentName = regexp.MustCompile(`t\.Run\([^,]*\bArgs\b`)

// TestNoSubtestIsNamedByItsArguments holds every test of the module to parity.EachCall: a subtest named by
// its arguments makes a temp folder path too long for a socket on Windows.
func TestNoSubtestIsNamedByItsArguments(t *testing.T) {
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, "_test.go") || entry.Name() == "subtest-names_test.go" {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for index, line := range strings.Split(string(text), "\n") {
			if argumentName.MatchString(line) {
				t.Errorf("%s:%d names a subtest by its arguments: run the calls through parity.EachCall", path, index+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
