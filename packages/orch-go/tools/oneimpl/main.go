// Command oneimpl finds each interface that one type implements. One adapter is a seam nothing varies at:
// the callers can take the type. The ones that predate the gate live in oneimpl-baseline.json, which only
// shrinks.
package main

import (
	"flag"
	"fmt"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// scanned are the package patterns whose shipped Go files the rule covers.
var scanned = []string{"./cmd/...", "./internal/..."}

func main() {
	path := flag.String("baseline", "oneimpl-baseline.json", "the interfaces that predate the gate")
	prune := flag.Bool("prune", false, "delete baseline lines gone from the code")
	flag.Parse()
	os.Exit(check(".", *path, *prune, os.Stdout))
}

// check runs the rule on the module at root, writes its findings to out, and returns the exit code.
func check(root string, baselinePath string, prune bool, out io.Writer) int {
	loaded, err := loader.Load(root, false, scanned...)
	if err != nil {
		fmt.Fprintf(out, "check:oneimpl FAIL %v\n", err)
		return 1
	}
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	found, err := soleAdapters(root, loaded)
	if err != nil {
		fmt.Fprintf(out, "check:oneimpl FAIL %v\n", err)
		return 1
	}
	return gate.Run(out, gate.Report{
		Tool:     "oneimpl",
		Path:     baselinePath,
		Shape:    `"<dir>.<interface> <- <dir>.<type>"`,
		Found:    found,
		Summary:  strconv.Itoa(len(found)) + " baseline interfaces left",
		PruneCmd: "go run ./tools/oneimpl -prune",
	}, prune)
}

// declared is one named type of the module and the file that declares it, relative to the module root.
type declared struct {
	named *types.Named
	file  string
}

func (d declared) label() string {
	return filepath.ToSlash(filepath.Dir(d.file)) + "." + d.named.Obj().Name()
}

// soleAdapters is one finding for each hand-written interface that exactly one named type of the module
// implements.
func soleAdapters(root string, loaded []*packages.Package) ([]gate.Finding, error) {
	all, err := namedTypes(root, loaded)
	if err != nil {
		return nil, err
	}
	found := []gate.Finding{}
	for _, each := range all {
		contract, isInterface := each.named.Underlying().(*types.Interface)
		if !isInterface || contract.NumMethods() == 0 || !loader.HandWritten(each.file) {
			continue
		}
		adapters := implementers(all, contract)
		if len(adapters) != 1 {
			continue
		}
		key := each.label() + " <- " + adapters[0].label()
		found = append(found, gate.Finding{Key: key, Message: key + ": one type implements this interface. Take the type, or show the second adapter. Never add it to the baseline."})
	}
	slices.SortFunc(found, func(a, b gate.Finding) int { return strings.Compare(a.Key, b.Key) })
	return found, nil
}

// namedTypes is each named type the packages declare at package level that has no type parameter.
func namedTypes(root string, loaded []*packages.Package) ([]declared, error) {
	all := []declared{}
	for _, pkg := range loaded {
		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			object, isType := scope.Lookup(name).(*types.TypeName)
			if !isType || object.IsAlias() {
				continue
			}
			named, isNamed := object.Type().(*types.Named)
			if !isNamed || named.TypeParams().Len() > 0 {
				continue
			}
			file, err := gate.File(root, pkg.Fset.Position(object.Pos()).Filename)
			if err != nil {
				return nil, err
			}
			all = append(all, declared{named: named, file: file})
		}
	}
	return all, nil
}

// implementers is each type of all that is no interface and meets contract, by value or by pointer.
func implementers(all []declared, contract *types.Interface) []declared {
	adapters := []declared{}
	for _, each := range all {
		if _, isInterface := each.named.Underlying().(*types.Interface); isInterface {
			continue
		}
		if types.Implements(each.named, contract) || types.Implements(types.NewPointer(each.named), contract) {
			adapters = append(adapters, each)
		}
	}
	return adapters
}
