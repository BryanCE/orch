package exported

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// reference says how a declaration is referred to: from another package (outside, as the class the
// references reach) and from anywhere (anywhere, as the class the references reach).
type reference struct {
	outside  class
	anywhere class
}

// referencesOf is, for each declaration key, the reach of the references to it across every package variant.
func referencesOf(loaded []*packages.Package) map[string]reference {
	references := map[string]reference{}
	for _, pkg := range loaded {
		if strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}
		userPath := strings.TrimSuffix(pkg.PkgPath, "_test")
		for identifier, object := range pkg.TypesInfo.Uses {
			if object.Pkg() == nil {
				continue
			}
			key := positionKey(pkg.Fset, originOf(object))
			reached := used
			if loader.IsTest(pkg.Fset.Position(identifier.Pos()).Filename) {
				reached = testOnly
			}
			held, ok := references[key]
			if !ok {
				held = reference{outside: unusedOutside, anywhere: unusedOutside}
			}
			held.anywhere = min(held.anywhere, reached)
			if userPath != object.Pkg().Path() {
				held.outside = min(held.outside, reached)
			}
			references[key] = held
		}
	}
	return references
}

// originOf is the declaration an instantiated method or field comes from.
func originOf(object types.Object) types.Object {
	switch typed := object.(type) {
	case *types.Func:
		return typed.Origin()
	case *types.Var:
		return typed.Origin()
	}
	return object
}

// candidate is an interface and how far each of its methods is called.
type candidate struct {
	shape   *types.Interface
	methods map[string]class
}

// interfaceReach is, for each method key of a concrete type, the class its best interface reaches: the
// method exists to satisfy an interface whose same-named method is called.
func interfaceReach(whole []*packages.Package, root string, references map[string]reference) map[string]class {
	byMethod := map[string][]candidate{}
	for _, shape := range interfacesOf(whole, root, references) {
		for method := range shape.methods {
			byMethod[method] = append(byMethod[method], shape)
		}
	}
	reach := map[string]class{}
	for _, pkg := range whole {
		scope := pkg.Types.Scope()
		for _, scoped := range scope.Names() {
			typeName, ok := scope.Lookup(scoped).(*types.TypeName)
			if !ok || typeName.IsAlias() {
				continue
			}
			named, ok := typeName.Type().(*types.Named)
			if !ok || types.IsInterface(named) {
				continue
			}
			for index := range named.NumMethods() {
				method := named.Method(index)
				if best, ok := bestInterface(named, method.Name(), byMethod); ok {
					reach[positionKey(pkg.Fset, method)] = best
				}
			}
		}
	}
	return reach
}

// bestInterface is the best class among the interfaces named, or a pointer to it, implements that have a method called method.
func bestInterface(named *types.Named, method string, byMethod map[string][]candidate) (class, bool) {
	best, found := unusedOutside, false
	for _, shape := range byMethod[method] {
		if types.Implements(named, shape.shape) || types.Implements(types.NewPointer(named), shape.shape) {
			best, found = min(best, shape.methods[method]), true
		}
	}
	return best, found
}

// interfacesOf is every interface type in the module and its imports, with how far each method is called.
// A method of an interface from outside the module counts as called: its caller is not ours to see.
func interfacesOf(whole []*packages.Package, root string, references map[string]reference) []candidate {
	var shapes []candidate
	seen := map[string]bool{}
	packages.Visit(whole, nil, func(pkg *packages.Package) {
		if seen[pkg.PkgPath] || pkg.Types == nil {
			return
		}
		seen[pkg.PkgPath] = true
		scope := pkg.Types.Scope()
		for _, scoped := range scope.Names() {
			typeName, ok := scope.Lookup(scoped).(*types.TypeName)
			if !ok {
				continue
			}
			if shape, ok := typeName.Type().Underlying().(*types.Interface); ok && shape.NumMethods() > 0 {
				shapes = append(shapes, candidateOf(pkg.Fset, shape, root, references))
			}
		}
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				if literal, ok := node.(*ast.InterfaceType); ok {
					if shape, ok := pkg.TypesInfo.TypeOf(literal).(*types.Interface); ok && shape.NumMethods() > 0 {
						shapes = append(shapes, candidateOf(pkg.Fset, shape, root, references))
					}
				}
				return true
			})
		}
	})
	if shape, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface); ok {
		shapes = append(shapes, candidateOf(token.NewFileSet(), shape, root, references))
	}
	return shapes
}

// candidateOf is shape with how far each of its methods is called.
func candidateOf(fset *token.FileSet, shape *types.Interface, root string, references map[string]reference) candidate {
	methods := map[string]class{}
	for index := range shape.NumMethods() {
		method := shape.Method(index)
		methods[method.Name()] = used
		if inModule(fset, method, root) {
			methods[method.Name()] = unusedOutside
			if held, ok := references[positionKey(fset, method)]; ok {
				methods[method.Name()] = held.anywhere
			}
		}
	}
	return candidate{shape: shape, methods: methods}
}

// inModule reports whether object is declared in a file under root.
func inModule(fset *token.FileSet, object types.Object, root string) bool {
	relative, err := filepath.Rel(root, fset.Position(object.Pos()).Filename)
	return err == nil && !strings.HasPrefix(relative, "..")
}
