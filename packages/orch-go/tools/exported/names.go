package exported

import (
	"cmp"
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// class says how far outside its package a name is used.
type class int

const (
	used class = iota
	testOnly
	unusedOutside
)

func (c class) String() string {
	return [...]string{"used", "test-only", "unused-outside"}[c]
}

// name is one exported identifier, method or struct field declared under internal.
type name struct {
	dir   string
	file  string
	line  int
	label string
	class class
}

// counts is a package's names by class.
type counts struct {
	dir           string
	used          int
	testOnly      int
	unusedOutside int
}

func (c counts) count() int { return c.used + c.testOnly + c.unusedOutside }

// declared is an exported name before it is classified: its position key, and the object it declares.
type declared struct {
	name   name
	key    string
	object types.Object
	json   bool
	// parent is the interface type an interface method belongs to; the method is as used as the type.
	parent types.Object
	// implements says the method satisfies an interface that has a method of its name.
	implements bool
}

// measure is every exported name declared under internal in the module at root, classified.
func measure(module loader.Module) ([]name, error) {
	declarations, err := classified(module)
	if err != nil {
		return nil, err
	}
	required := requiredExports(module)
	names := make([]name, 0, len(declarations))
	for _, declaration := range declarations {
		if declaration.name.class != used && required(declaration) {
			continue
		}
		names = append(names, declaration.name)
	}
	slices.SortFunc(names, func(a, b name) int {
		return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line), cmp.Compare(a.label, b.label))
	})
	return names, nil
}

// classified is every exported declaration under internal in the module, with its class and whether an
// interface reaches it.
func classified(module loader.Module) ([]declared, error) {
	absolute, err := filepath.Abs(module.Root)
	if err != nil {
		return nil, err
	}
	loaded := module.All
	whole := wholePackages(loaded)
	declarations := declarationsOf(whole, absolute)
	references := referencesOf(loaded)
	satisfied := interfaceReach(whole, absolute, references)
	production := productionImported(loaded)
	for index, declaration := range declarations {
		reached := classify(loaded[0].Fset, declaration, references, satisfied)
		if reached == testOnly && !production[declaration.object.Pkg().Path()] {
			reached = used
		}
		declarations[index].name.class = reached
		_, declarations[index].implements = satisfied[declaration.key]
	}
	return declarations, nil
}

// classify is the class of a declared name given every reference to it.
func classify(fset *token.FileSet, declaration declared, references map[string]reference, satisfied map[string]class) class {
	if declaration.json {
		return used
	}
	reached := unusedOutside
	key := declaration.key
	if declaration.parent != nil {
		key = positionKey(fset, declaration.parent)
	}
	if held, ok := references[key]; ok {
		reached = held.outside
	}
	if viaInterface, ok := satisfied[declaration.key]; ok {
		reached = min(reached, viaInterface)
	}
	return reached
}

// tally groups names by directory, sorted by unused-outside descending and then by directory.
func tally(names []name) []counts {
	byDir := map[string]*counts{}
	for _, entry := range names {
		row, ok := byDir[entry.dir]
		if !ok {
			row = &counts{dir: entry.dir}
			byDir[entry.dir] = row
		}
		switch entry.class {
		case used:
			row.used++
		case testOnly:
			row.testOnly++
		case unusedOutside:
			row.unusedOutside++
		default:
			panic(fmt.Sprintf("exported: unhandled class %d", entry.class))
		}
	}
	rows := make([]counts, 0, len(byDir))
	for _, row := range byDir {
		rows = append(rows, *row)
	}
	slices.SortFunc(rows, func(a, b counts) int {
		return cmp.Or(cmp.Compare(b.unusedOutside, a.unusedOutside), cmp.Compare(a.dir, b.dir))
	})
	return rows
}

// wholePackages is each package once, in its form without test files, so every type in it is one object.
func wholePackages(loaded []*packages.Package) []*packages.Package {
	var whole []*packages.Package
	for _, pkg := range loaded {
		if pkg.ID == pkg.PkgPath {
			whole = append(whole, pkg)
		}
	}
	return whole
}

// positionKey is where an object is declared, as "<file>:<line>:<column>". The same declaration has one key
// in every variant of its package.
func positionKey(fset *token.FileSet, object types.Object) string {
	position := fset.Position(object.Pos())
	return fmt.Sprintf("%s:%d:%d", position.Filename, position.Line, position.Column)
}

// declarationsOf is each exported package-level name, and each exported method and struct field of its
// exported types (no other package reaches a member of an unexported type), declared in a hand-written non-test file under internal.
func declarationsOf(whole []*packages.Package, root string) []declared {
	var found []declared
	for _, pkg := range whole {
		scope := pkg.Types.Scope()
		for _, scoped := range scope.Names() {
			object := scope.Lookup(scoped)
			add := func(member types.Object, label string, json bool, parent types.Object) {
				position := pkg.Fset.Position(member.Pos())
				relative, err := filepath.Rel(root, position.Filename)
				if err != nil || !countsAsSource(filepath.ToSlash(relative)) {
					return
				}
				found = append(found, declared{
					name:   name{dir: filepath.ToSlash(filepath.Dir(relative)), file: filepath.ToSlash(relative), line: position.Line, label: label},
					key:    positionKey(pkg.Fset, member),
					object: member,
					json:   json,
					parent: parent,
				})
			}
			if object.Exported() {
				add(object, object.Name(), false, nil)
			}
			typeName, ok := object.(*types.TypeName)
			if !ok || typeName.IsAlias() || !typeName.Exported() {
				continue
			}
			if named, ok := typeName.Type().(*types.Named); ok {
				membersOf(named, add)
			}
		}
	}
	return found
}

// countsAsSource reports whether relative is a hand-written, non-test file under internal.
func countsAsSource(relative string) bool {
	return strings.HasPrefix(relative, "internal/") && loader.HandWritten(relative)
}

// membersOf adds each exported method of named, and each exported field of its struct, to add. A field
// with a json tag is added as encoded.
func membersOf(named *types.Named, add func(member types.Object, label string, json bool, parent types.Object)) {
	owner := named.Obj().Name()
	for index := range named.NumMethods() {
		if method := named.Method(index); method.Exported() {
			add(method, owner+"."+method.Name(), false, nil)
		}
	}
	switch shape := named.Underlying().(type) {
	case *types.Struct:
		for index := range shape.NumFields() {
			if field := shape.Field(index); field.Exported() {
				add(field, owner+"."+field.Name(), hasJSONTag(shape.Tag(index)), nil)
			}
		}
	case *types.Interface:
		for index := range shape.NumExplicitMethods() {
			if method := shape.ExplicitMethod(index); method.Exported() {
				add(method, owner+"."+method.Name(), false, named.Obj())
			}
		}
	}
}

func hasJSONTag(tag string) bool {
	return strings.Contains(tag, `json:"`) && !strings.Contains(tag, `json:"-"`)
}
