// Package loader finds the Go code a check tool reads: the module's packages with syntax and type
// information, and which files a person wrote.
package loader

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/packages"
)

const mode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

// Load loads the packages matching patterns in the module at root, with their test files when tests is
// set. It returns an error for the first package that does not type-check.
func Load(root string, tests bool, patterns ...string) ([]*packages.Package, error) {
	loaded, err := packages.Load(&packages.Config{Mode: mode, Dir: root, Tests: tests}, patterns...)
	if err != nil {
		return nil, err
	}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("%s does not type-check: %v", pkg.PkgPath, pkg.Errors[0])
		}
	}
	return loaded, nil
}

// IsTest reports whether name is a Go test file.
func IsTest(name string) bool { return strings.HasSuffix(name, "_test.go") }

// HandWritten reports whether name is a Go file a person wrote that ships: no test, no generated file.
func HandWritten(name string) bool {
	return strings.HasSuffix(name, ".go") && !IsTest(name) && !strings.HasSuffix(name, ".gen.go")
}
