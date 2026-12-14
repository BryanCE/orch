// Package loader loads the packages of a module with syntax and type information, for the tools that
// read code by its types.
package loader

import (
	"fmt"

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
