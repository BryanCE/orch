// Command twins finds each hand-written struct that restates a generated one: the same JSON keys, declared
// a second time. The twins that predate the gate live in twins-baseline.json, which only shrinks.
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

// shape is one struct declaration: where it is, its name and its JSON keys, sorted.
type shape struct {
	dir  string
	name string
	keys []string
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
	hand, generated, err := shapes(root)
	if err != nil {
		fmt.Fprintf(out, "check:twins FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	found := twins(hand, generated)
	return gate.Run(out, gate.Report{
		Tool:     "twins",
		Path:     baselinePath,
		Shape:    `"<dir>.<hand struct> ~ <dir>.<generated struct>"`,
		Found:    found,
		Summary:  strconv.Itoa(len(found)) + " baseline twins left",
		PruneCmd: "go run ./tools/twins -prune",
	}, prune)
}

// shapes is each struct with JSON keys under root's scanned directory, split into the hand-written ones
// and the generated ones. Test files hold neither.
func shapes(root string) (hand, generated []shape, err error) {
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
		if loader.HandWritten(path) {
			hand = append(hand, structsOf(parsed, dir)...)
		} else {
			generated = append(generated, structsOf(parsed, dir)...)
		}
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

// twins is one finding for each hand-written struct that shares enough keys with a generated one, paired
// with the generated struct it shares the most with.
func twins(hand, generated []shape) []gate.Finding {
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
		found = append(found, gate.Finding{Key: key, Message: fmt.Sprintf("%s: %d%% of the keys are the same. Declare `type %s = %s.%s` and delete the struct. Never add it to the baseline.", key, percent, written.name, filepath.Base(closest.dir), closest.name)})
	}
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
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
