package backends

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// behindAgentRecords are the packages that know what holds orchd's records. A backend reaches an
// agent's records through types.AgentRecords, which orchd gives it, and imports none of them.
var behindAgentRecords = []string{"internal/store", "internal/presence", "internal/processplace"}

func TestNoBackendImportsWhatHoldsTheRecords(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			for _, behind := range behindAgentRecords {
				if strings.HasSuffix(imported, behind) || strings.Contains(imported, behind+"/") {
					t.Errorf("internal/backends/%s imports %s: a backend reaches agent records through types.AgentRecords", filepath.ToSlash(path), imported)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
