// Command twins finds each hand-written struct or enum that restates a generated one: the same JSON keys,
// or the same constant values, declared a second time. The twins that predate the gate live in twins-baseline.json, which only shrinks.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

const (
	scanned = "internal"
	// fewestKeys is the least JSON keys a struct has before two structs with the same keys are a twin.
	fewestKeys = 3
	// sharedPercent is the share of the larger struct's keys the two hold in common, at which the
	// hand-written one is a twin.
	sharedPercent = 80
)

// maxAliasDepth stops a named type that resolves back to itself, as a type parameter named like a type does.
const maxAliasDepth = 8

// kind is the JSON kind of a Go field type. kindUnknown matches every kind.
type kind int

const (
	kindUnknown kind = iota
	kindString
	kindNumber
	kindBool
	kindArray
	kindObject
)

// key is one JSON key of a struct, or one constant value of an enum, with the JSON kind of its field.
type key struct {
	name string
	kind kind
	// optional: the key may be absent (omitempty or omitzero). A required key and an optional one are two schemas.
	optional bool
}

// typeTable is the underlying type expression of each named type, keyed by "<dir>.<name>".
type typeTable map[string]ast.Expr

// sourceFile is one parsed non-test file and the directory it sits in.
type sourceFile struct {
	path string
	dir  string
	file *ast.File
}

// shape is one struct or enum declaration: where it is, its name, and its JSON keys or constant values,
// sorted by name.
type shape struct {
	dir  string
	name string
	keys []key
}

// builtinKind is the JSON kind of a predeclared Go type name, and false for any other name.
func builtinKind(name string) (kind, bool) {
	switch name {
	case "string":
		return kindString, true
	case "bool":
		return kindBool, true
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64",
		"uintptr", "float32", "float64", "byte", "rune":
		return kindNumber, true
	}
	return kindUnknown, false
}

// shapes is the struct and the enum declarations of a set of files.
type shapes struct {
	structs []shape
	enums   []shape
}

func (s shape) label() string { return s.dir + "." + s.name }

func main() {
	path := flag.String("baseline", "twins-baseline.json", "the twins that predate the gate")
	prune := flag.Bool("prune", false, "delete baseline twins gone from the code")
	flag.Parse()
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check runs the rule on the module at root, writes its findings to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	hand, generated, err := shapesUnder(root)
	if err != nil {
		gate.Say(out, "check:twins FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	found := append(twins(hand.structs, generated.structs, "keys"), twins(hand.enums, generated.enums, "values")...)
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
	return gate.Run(out, gate.Report{
		Check:    gate.CheckTwins,
		Path:     baselinePath,
		Shape:    `"<dir>.<hand struct> ~ <dir>.<generated struct>"`,
		Found:    found,
		Summary:  strconv.Itoa(len(found)) + " baseline twins left",
		PruneCmd: "go run ./tools/twins -prune",
	}, prune)
}

// shapesUnder is each struct with JSON keys and each enum under root's scanned directory, split into the
// hand-written ones and the generated ones. Test files hold neither.
func shapesUnder(root string) (hand, generated shapes, err error) {
	sources, declared, err := parseSources(root)
	if err != nil {
		return hand, generated, err
	}
	for _, source := range sources {
		target := &generated
		if loader.HandWritten(source.path) {
			target = &hand
		}
		target.structs = append(target.structs, structsOf(source.file, source.dir, declared)...)
		target.enums = append(target.enums, enumsOf(source.file, source.dir)...)
	}
	return hand, generated, nil
}

// parseSources is every non-test file under root's scanned directory, and the named types they declare.
func parseSources(root string) ([]sourceFile, typeTable, error) {
	sources := []sourceFile{}
	declared := typeTable{}
	err := filepath.WalkDir(filepath.Join(root, scanned), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || loader.IsTest(path) {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir, err := gate.File(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		sources = append(sources, sourceFile{path: path, dir: dir, file: parsed})
		declareTypes(declared, parsed, dir)
		return nil
	})
	return sources, declared, err
}

func declareTypes(declared typeTable, file *ast.File, dir string) {
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			if named, isType := spec.(*ast.TypeSpec); isType {
				declared[dir+"."+named.Name.Name] = named.Type
			}
		}
	}
}

func structsOf(file *ast.File, dir string, declared typeTable) []shape {
	found := []shape{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if structure, isStruct := spec.Type.(*ast.StructType); isStruct {
			if keys := jsonKeys(structure, dir, declared); len(keys) >= fewestKeys {
				found = append(found, shape{dir: dir, name: spec.Name.Name, keys: keys})
			}
		}
		return true
	})
	return found
}

// enumsOf is each named type of file with at least two typed string constants, keyed by its constant values.
func enumsOf(file *ast.File, dir string) []shape {
	found := []shape{}
	for name, texts := range enumConstTexts(file) {
		if len(texts) >= 2 {
			found = append(found, shape{dir: dir, name: name, keys: sortedKeys(texts, kindUnknown)})
		}
	}
	return found
}

// enumConstTexts is the string value of each typed string constant of file, keyed by its type name.
func enumConstTexts(file *ast.File) map[string][]string {
	values := map[string][]string{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			constant, isValue := spec.(*ast.ValueSpec)
			if !isValue || len(constant.Values) != 1 {
				continue
			}
			named, isNamed := constant.Type.(*ast.Ident)
			literal, isLiteral := constant.Values[0].(*ast.BasicLit)
			if !isNamed || !isLiteral || literal.Kind != token.STRING {
				continue
			}
			if text, err := strconv.Unquote(literal.Value); err == nil {
				values[named.Name] = append(values[named.Name], text)
			}
		}
	}
	return values
}

func sortedKeys(names []string, fieldKind kind) []key {
	keys := make([]key, 0, len(names))
	for _, name := range names {
		keys = append(keys, key{name: name, kind: fieldKind})
	}
	sortKeys(keys)
	return keys
}

func sortKeys(keys []key) {
	slices.SortFunc(keys, func(a, b key) int { return strings.Compare(a.name, b.name) })
}

// jsonKeys is the JSON key of each field of structure that has one, with its kind, sorted by name.
func jsonKeys(structure *ast.StructType, dir string, declared typeTable) []key {
	keys := []key{}
	for _, field := range structure.Fields.List {
		if field.Tag == nil {
			continue
		}
		tag, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			continue
		}
		name, options, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
		if name != "" && name != "-" {
			optional := strings.Contains(options, "omitempty") || strings.Contains(options, "omitzero")
			keys = append(keys, key{name: name, kind: kindOf(field.Type, dir, declared, 0), optional: optional})
		}
	}
	sortKeys(keys)
	return keys
}

// kindOf is the JSON kind of a field type: pointers dropped, named types of dir resolved, a generic
// wrapper read as its type argument. What it cannot see is kindUnknown.
func kindOf(expr ast.Expr, dir string, declared typeTable, depth int) kind {
	switch typed := expr.(type) {
	case *ast.Ident:
		return identKind(typed.Name, dir, declared, depth)
	case *ast.StarExpr:
		return kindOf(typed.X, dir, declared, depth)
	case *ast.IndexExpr:
		return kindOf(typed.Index, dir, declared, depth)
	case *ast.ArrayType:
		return kindArray
	case *ast.MapType, *ast.StructType:
		return kindObject
	}
	return kindUnknown
}

func identKind(name, dir string, declared typeTable, depth int) kind {
	if builtin, ok := builtinKind(name); ok {
		return builtin
	}
	underlying, named := declared[dir+"."+name]
	if !named || depth >= maxAliasDepth {
		return kindUnknown
	}
	return kindOf(underlying, dir, declared, depth+1)
}

// twins is one finding for each hand-written shape that shares enough keys with a generated one, paired
// with the generated shape it shares the most with. noun names what the keys are in the report.
func twins(hand, generated []shape, noun string) []gate.Finding {
	found := []gate.Finding{}
	for _, written := range hand {
		closest, percent := shape{}, 0
		for _, candidate := range generated {
			if shared := sharedKeys(written.keys, candidate.keys); shared > percent {
				closest, percent = candidate, shared
			}
		}
		if percent < sharedPercent {
			continue
		}
		key := written.label() + " ~ " + closest.label()
		found = append(found, gate.Finding{Key: key, Message: fmt.Sprintf("%s: %d%% of the %s are the same. Declare `type %s = %s.%s`.", key, percent, noun, written.name, filepath.Base(closest.dir), closest.name)})
	}
	return found
}

// sharedKeys is the percent of the larger key set that both sorted key sets hold with the same kind.
func sharedKeys(a, b []key) int {
	shared := 0
	for _, held := range a {
		at, found := slices.BinarySearchFunc(b, held.name, func(other key, name string) int { return strings.Compare(other.name, name) })
		if found && sameKind(held.kind, b[at].kind) && held.optional == b[at].optional {
			shared++
		}
	}
	return shared * 100 / max(len(a), len(b))
}

func sameKind(a, b kind) bool { return a == b || a == kindUnknown || b == kindUnknown }
