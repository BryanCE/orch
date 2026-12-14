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

// shape is one struct or enum declaration: where it is, its name, and its JSON keys or constant values,
// sorted.
type shape struct {
	dir  string
	name string
	keys []string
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
		fmt.Fprintf(out, "check:twins FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	found := append(twins(hand.structs, generated.structs, "keys"), twins(hand.enums, generated.enums, "values")...)
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
	return gate.Run(out, gate.Report{
		Tool:     "twins",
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
	err = filepath.WalkDir(filepath.Join(root, scanned), func(path string, entry fs.DirEntry, err error) error {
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
		target := &generated
		if loader.HandWritten(path) {
			target = &hand
		}
		target.structs = append(target.structs, structsOf(parsed, dir)...)
		target.enums = append(target.enums, enumsOf(parsed, dir)...)
		return nil
	})
	return hand, generated, err
}

func structsOf(file *ast.File, dir string) []shape {
	found := []shape{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if structure, isStruct := spec.Type.(*ast.StructType); isStruct {
			if keys := jsonKeys(structure); len(keys) >= fewestKeys {
				found = append(found, shape{dir: dir, name: spec.Name.Name, keys: keys})
			}
		}
		return true
	})
	return found
}

// enumsOf is each named type of file with at least two typed string constants, keyed by its constant values.
func enumsOf(file *ast.File, dir string) []shape {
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
	found := []shape{}
	for name, keys := range values {
		if len(keys) >= 2 {
			slices.Sort(keys)
			found = append(found, shape{dir: dir, name: name, keys: keys})
		}
	}
	return found
}

// jsonKeys is the JSON key of each field of structure that has one, sorted.
func jsonKeys(structure *ast.StructType) []string {
	keys := []string{}
	for _, field := range structure.Fields.List {
		if field.Tag == nil {
			continue
		}
		tag, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			continue
		}
		key, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
		if key != "" && key != "-" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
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
		found = append(found, gate.Finding{Key: key, Message: fmt.Sprintf("%s: %d%% of the %s are the same. Delete %s; every use takes %s.%s, with no alias. Never add it to the baseline.", key, percent, noun, written.name, filepath.Base(closest.dir), closest.name)})
	}
	return found
}

// sharedKeys is the percent of the larger key set that both sorted key sets hold.
func sharedKeys(a, b []string) int {
	shared := 0
	for _, key := range a {
		if _, held := slices.BinarySearch(b, key); held {
			shared++
		}
	}
	return shared * 100 / max(len(a), len(b))
}
