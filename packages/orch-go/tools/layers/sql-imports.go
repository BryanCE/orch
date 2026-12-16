package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// databaseImports are the packages only the store imports: the store owns the database, and every other
// package asks it for a unit of work. The rule has no baseline.
var databaseImports = []string{"database/sql", "modernc.org/sqlite"}

// storeDir is the directory that owns the database, with everything under it.
const storeDir = "internal/store/"

// databaseLoad is one file outside the store that imports a database package.
type databaseLoad struct {
	file string
	pkg  string
}

func (l databaseLoad) failure() string {
	return l.file + " imports " + l.pkg + ": only internal/store touches the database. Ask the store for a unit of work with Atomically."
}

// databaseLoads lists every Go file under the scanned roots, test files included, that is not in the store
// and imports a database package.
func databaseLoads(root string) ([]databaseLoad, error) {
	var found []databaseLoad
	for _, top := range scannedRoots {
		scanRoot := filepath.Join(root, top)
		if _, err := os.Stat(scanRoot); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(scanRoot, func(filePath string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(filePath, ".go") {
				return err
			}
			imports, err := findDatabaseImports(root, filePath)
			found = append(found, imports...)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

// findDatabaseImports lists the database imports of one file outside the store, with the file's path from
// root. A file in the store has none.
func findDatabaseImports(root, filePath string) ([]databaseLoad, error) {
	rel, err := filepath.Rel(root, filePath)
	if err != nil {
		return nil, err
	}
	rel = filepath.ToSlash(rel)
	if strings.HasPrefix(rel, storeDir) {
		return nil, nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var found []databaseLoad
	for _, spec := range parsed.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if slices.Contains(databaseImports, target) {
			found = append(found, databaseLoad{file: rel, pkg: target})
		}
	}
	return found, nil
}
