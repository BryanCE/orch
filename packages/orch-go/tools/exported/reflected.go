package exported

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// reach is what reflection can read in the module: each struct type a value of which, or of a type that
// holds it, goes where reflection can read it, and the struct type that owns each field.
type reach struct {
	reflected map[string]bool
	owner     map[string]string
}

// fieldReflected reports whether reflection can read the struct that declares field: its name is then a
// key of encoding/json, fmt or a template, and keeps its exported form.
func (r reach) fieldReflected(fset *token.FileSet, field *types.Var) bool {
	owner, ok := r.owner[positionKey(fset, field)]
	return !ok || r.reflected[owner]
}

// reachOf finds what reflection can read: a value passed where the parameter is an empty interface or a
// type parameter, or placed in a composite literal slot of an empty interface. A generic helper hands its
// value on, so a type parameter counts as reflection too.
func reachOf(loaded []*packages.Package) reach {
	found := reach{reflected: map[string]bool{}, owner: map[string]string{}}
	for _, pkg := range loaded {
		if pkg.TypesInfo == nil {
			continue
		}
		found.ownFields(pkg)
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				for _, value := range reflectedValues(pkg.TypesInfo, node) {
					found.mark(pkg.Fset, pkg.TypesInfo.TypeOf(value), map[types.Type]bool{})
				}
				return true
			})
		}
	}
	return found
}

// ownFields records the struct type that owns each field pkg declares.
func (r reach) ownFields(pkg *packages.Package) {
	scope := pkg.Types.Scope()
	for _, scoped := range scope.Names() {
		typeName, ok := scope.Lookup(scoped).(*types.TypeName)
		if !ok {
			continue
		}
		shape, ok := typeName.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		for index := range shape.NumFields() {
			r.owner[positionKey(pkg.Fset, shape.Field(index))] = positionKey(pkg.Fset, typeName)
		}
	}
}

// reflectedValues is each expression node hands to a slot reflection can read.
func reflectedValues(info *types.Info, node ast.Node) []ast.Expr {
	switch typed := node.(type) {
	case *ast.CallExpr:
		signature, ok := info.TypeOf(typed.Fun).Underlying().(*types.Signature)
		if !ok {
			return nil
		}
		var values []ast.Expr
		for index, argument := range typed.Args {
			if opaque(parameterType(signature, index)) {
				values = append(values, argument)
			}
		}
		return values
	case *ast.CompositeLit:
		return opaqueElements(info, typed)
	}
	return nil
}

// opaqueElements is each element of literal whose slot is an empty interface.
func opaqueElements(info *types.Info, literal *ast.CompositeLit) []ast.Expr {
	var values []ast.Expr
	for _, element := range literal.Elts {
		value := element
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			value = pair.Value
		}
		if slot, ok := info.Types[value]; ok && slot.Type != nil && opaque(slotType(info, literal, element)) {
			values = append(values, value)
		}
	}
	return values
}

// slotType is the type the literal's element goes into.
func slotType(info *types.Info, literal *ast.CompositeLit, element ast.Expr) types.Type {
	switch shape := info.TypeOf(literal).Underlying().(type) {
	case *types.Slice:
		return shape.Elem()
	case *types.Array:
		return shape.Elem()
	case *types.Map:
		return shape.Elem()
	case *types.Struct:
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := pair.Key.(*ast.Ident); ok {
				for index := range shape.NumFields() {
					if shape.Field(index).Name() == key.Name {
						return shape.Field(index).Type()
					}
				}
			}
		}
	}
	return nil
}

// parameterType is the type of the argument at index, the element type for a variadic tail.
func parameterType(signature *types.Signature, index int) types.Type {
	params := signature.Params()
	if params.Len() == 0 {
		return nil
	}
	if signature.Variadic() && index >= params.Len()-1 {
		if tail, ok := params.At(params.Len() - 1).Type().(*types.Slice); ok {
			return tail.Elem()
		}
	}
	if index >= params.Len() {
		return nil
	}
	return params.At(index).Type()
}

// opaque reports whether a value in a slot of this type loses its static type: an empty interface or a
// type parameter.
func opaque(slot types.Type) bool {
	switch typed := slot.(type) {
	case nil:
		return false
	case *types.TypeParam:
		return true
	case *types.Interface:
		return typed.Empty()
	}
	if shape, ok := slot.Underlying().(*types.Interface); ok {
		return shape.Empty()
	}
	return false
}

// mark records each struct type that held holds, through fields, pointers, slices, arrays, maps and channels.
func (r reach) mark(fset *token.FileSet, held types.Type, seen map[types.Type]bool) {
	if held == nil || seen[held] {
		return
	}
	seen[held] = true
	switch typed := held.(type) {
	case *types.Named:
		if _, ok := typed.Underlying().(*types.Struct); ok {
			r.reflected[positionKey(fset, typed.Origin().Obj())] = true
		}
		r.mark(fset, typed.Underlying(), seen)
	case *types.Alias:
		r.mark(fset, types.Unalias(typed), seen)
	default:
		for _, inner := range heldTypes(held) {
			r.mark(fset, inner, seen)
		}
	}
}

// heldTypes is each type a value of held holds directly: its fields, or its element and key.
func heldTypes(held types.Type) []types.Type {
	switch typed := held.(type) {
	case *types.Struct:
		inner := make([]types.Type, 0, typed.NumFields())
		for index := range typed.NumFields() {
			inner = append(inner, typed.Field(index).Type())
		}
		return inner
	case *types.Map:
		return []types.Type{typed.Key(), typed.Elem()}
	case interface{ Elem() types.Type }:
		return []types.Type{typed.Elem()}
	}
	return nil
}
