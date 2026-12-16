// Package loader finds the Go code a check tool reads: the module's packages with syntax and type
// information, and which files a person wrote.
package loader

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/packages"
)

const mode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports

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

// LoadUsable loads every package of the module at root with its tests, and keeps the ones that type-check.
// broken holds the Go files of each package that does not: an edit in progress elsewhere leaves the rest usable.
func LoadUsable(root string) (module Module, broken []string, err error) {
	loaded, err := packages.Load(&packages.Config{Mode: mode, Dir: root, Tests: true}, "./...")
	if err != nil {
		return Module{}, nil, err
	}
	usable := make([]*packages.Package, 0, len(loaded))
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			broken = append(broken, pkg.GoFiles...)
			continue
		}
		usable = append(usable, pkg)
	}
	return Module{Root: root, All: usable}, broken, nil
}

// IsTest reports whether name is a Go test file.
func IsTest(name string) bool { return strings.HasSuffix(name, "_test.go") }

// HandWritten reports whether name is a Go file a person wrote that ships: no test, no generated file.
func HandWritten(name string) bool {
	return strings.HasSuffix(name, ".go") && !IsTest(name) && !strings.HasSuffix(name, ".gen.go")
}

// Module is every package of one module, loaded one time with its tests.
type Module struct {
	Root string
	All  []*packages.Package
}

// LoadModule loads every package of the module at root, with its tests.
func LoadModule(root string) (Module, error) {
	loaded, err := Load(root, true, "./...")
	return Module{Root: root, All: loaded}, err
}

// Shipped is the module's packages as they ship: no test variant of a package, no test binary.
func (m Module) Shipped() []*packages.Package {
	shipped := []*packages.Package{}
	for _, pkg := range m.All {
		if pkg.ID == pkg.PkgPath && !strings.HasSuffix(pkg.ID, ".test") {
			shipped = append(shipped, pkg)
		}
	}
	return shipped
}

// Scanned reports whether the file at name, relative to the module root, is code the rules cover: a
// hand-written file of a command or of an internal package.
func Scanned(name string) bool {
	return HandWritten(name) && (strings.HasPrefix(name, "cmd/") || strings.HasPrefix(name, "internal/"))
}
