package exported

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/packages"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

// site is one identifier that refers to a declaration.
type site struct {
	file   string
	offset int
	// external says the identifier sits in the package's external test package.
	external bool
}

// edit replaces from with to at offset of one file.
type edit struct {
	offset int
	from   string
	to     string
}

// duckTyped reports whether name is a method name the standard library reaches through an interface it
// declares inline, which the load does not see. A method of one of these names keeps its name.
func duckTyped(name string) bool {
	switch name {
	case "Unwrap", "Is", "As", "Timeout", "Temporary", "Error", "String":
		return true
	}
	return false
}

// unexporting is one run of Unexport: what the module holds, and what the run decided.
type unexporting struct {
	fset    *token.FileSet
	sites   map[string][]site
	taken   map[string]map[string]bool
	inField map[string]bool
	edits   map[string][]edit
	bridges map[string][]string
	clause  map[string]string
	skipped map[string]int
	renamed int
}

// Unexport renames each package-level name and method that nothing outside its package uses to its
// unexported form, with each reference to it. A name the package's external test uses gets a line in the
// folder's export_test.go. It writes one line per name it leaves and why, and returns the exit code.
func Unexport(module loader.Module, out io.Writer) int {
	declarations, err := classified(module)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	wanted := map[string]bool{}
	for _, declaration := range declarations {
		if declaration.name.class == unusedOutside {
			wanted[declaration.key] = true
		}
	}
	run := unexporting{
		fset:    module.All[0].Fset,
		sites:   sitesOf(module.All, wanted),
		taken:   takenNames(module.All),
		inField: embeddedTypes(module.All),
		edits:   map[string][]edit{},
		bridges: map[string][]string{},
		clause:  map[string]string{},
		skipped: map[string]int{},
	}
	for _, declaration := range declarations {
		if declaration.name.class != unusedOutside {
			continue
		}
		if reason := run.rename(declaration); reason != "" {
			run.skipped[reason]++
			gate.Say(out, "%s:%d %s kept: %s\n", declaration.name.file, declaration.name.line, declaration.name.label, reason)
		}
	}
	if err := run.write(); err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	gate.Say(out, "check:exported unexported %d names; kept %v\n", run.renamed, run.skipped)
	return 0
}

// rename plans the rename of one declaration, or returns why the name stays.
func (u *unexporting) rename(declaration declared) string {
	object := declaration.object
	from := object.Name()
	to := unexportedForm(from)
	directory := filepath.Dir(u.fset.Position(object.Pos()).Filename)
	if reason := u.refusal(declaration, to, directory); reason != "" {
		return reason
	}
	found := u.sites[declaration.key]
	bridged := false
	for _, at := range found {
		if filepath.Dir(at.file) != directory || strings.HasSuffix(at.file, ".gen.go") {
			return "a reference sits in generated code or another folder"
		}
		bridged = bridged || at.external
	}
	if len(found) < 2 {
		return "nothing refers to it: delete it"
	}
	if bridged {
		line := bridgeLine(object, from, to)
		if line == "" {
			return "the external test uses it and it has no alias form"
		}
		u.bridges[directory] = append(u.bridges[directory], line)
		u.clause[directory] = object.Pkg().Name()
	}
	u.taken[directory][to] = true
	for _, at := range found {
		if !at.external {
			u.edits[at.file] = append(u.edits[at.file], edit{offset: at.offset, from: from, to: to})
		}
	}
	u.renamed++
	return ""
}

// refusal is why declaration cannot take the name to, or "" when it can.
func (u *unexporting) refusal(declaration declared, to string, directory string) string {
	object := declaration.object
	switch {
	case to == object.Name():
		return "it has no unexported form"
	case token.Lookup(to).IsKeyword() || types.Universe.Lookup(to) != nil:
		return "its unexported form is a keyword or a builtin"
	case u.taken[directory][to]:
		return "its unexported form is taken in the package"
	case u.inField[declaration.key]:
		return "a struct embeds it"
	}
	return memberRefusal(declaration)
}

// memberRefusal is why a struct field or a method keeps its name, or "" for any other declaration.
func memberRefusal(declaration declared) string {
	switch typed := declaration.object.(type) {
	case *types.Var:
		if typed.IsField() {
			return "it is a struct field"
		}
	case *types.Func:
		signature, ok := typed.Type().(*types.Signature)
		if !ok || signature.Recv() == nil {
			return ""
		}
		if declaration.parent != nil {
			return "it is an interface method"
		}
		if declaration.implements || duckTyped(typed.Name()) {
			return "it satisfies an interface"
		}
	}
	return ""
}

// bridgeLine is the export_test.go line that gives the external test the name from, or "" when the
// declaration has no alias form: a method, a variable, a generic.
func bridgeLine(object types.Object, from string, to string) string {
	switch typed := object.(type) {
	case *types.Const:
		return fmt.Sprintf("const %s = %s", from, to)
	case *types.TypeName:
		if named, ok := typed.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
			return ""
		}
		return fmt.Sprintf("type %s = %s", from, to)
	case *types.Func:
		signature, ok := typed.Type().(*types.Signature)
		if !ok || signature.Recv() != nil || signature.TypeParams().Len() > 0 {
			return ""
		}
		return fmt.Sprintf("var %s = %s", from, to)
	}
	return ""
}

// unexportedForm is name with its leading capitals lowered: Name is name, ID is id, HTTPClient is httpClient.
func unexportedForm(name string) string {
	runes := []rune(name)
	capitals := 0
	for capitals < len(runes) && unicode.IsUpper(runes[capitals]) {
		capitals++
	}
	lowered := capitals
	if capitals > 1 && capitals < len(runes) && unicode.IsLower(runes[capitals]) {
		lowered = capitals - 1
	}
	for index := range lowered {
		runes[index] = unicode.ToLower(runes[index])
	}
	return string(runes)
}

// sitesOf is, for each wanted declaration key, every identifier that declares or refers to it.
func sitesOf(loaded []*packages.Package, wanted map[string]bool) map[string][]site {
	found := map[string][]site{}
	seen := map[string]bool{}
	for _, pkg := range loaded {
		if strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}
		external := strings.HasSuffix(pkg.PkgPath, "_test")
		record := func(identifier *ast.Ident, object types.Object) {
			if object == nil || object.Pkg() == nil {
				return
			}
			key := positionKey(pkg.Fset, originOf(object))
			if !wanted[key] {
				return
			}
			position := pkg.Fset.Position(identifier.Pos())
			at := fmt.Sprintf("%s:%d", position.Filename, position.Offset)
			if seen[at] {
				return
			}
			seen[at] = true
			found[key] = append(found[key], site{file: position.Filename, offset: position.Offset, external: external})
		}
		for identifier, object := range pkg.TypesInfo.Defs {
			record(identifier, object)
		}
		for identifier, object := range pkg.TypesInfo.Uses {
			record(identifier, object)
		}
	}
	return found
}

// takenNames is, for each folder, every name something in it declares or imports under.
func takenNames(loaded []*packages.Package) map[string]map[string]bool {
	taken := map[string]map[string]bool{}
	take := func(fset *token.FileSet, pos token.Pos, name string) {
		directory := filepath.Dir(fset.Position(pos).Filename)
		if taken[directory] == nil {
			taken[directory] = map[string]bool{}
		}
		taken[directory][name] = true
	}
	for _, pkg := range loaded {
		for identifier := range pkg.TypesInfo.Defs {
			take(pkg.Fset, identifier.Pos(), identifier.Name)
		}
		for node, object := range pkg.TypesInfo.Implicits {
			if _, ok := object.(*types.PkgName); ok {
				take(pkg.Fset, node.Pos(), object.Name())
			}
		}
	}
	return taken
}

// embeddedTypes is the key of each type a struct embeds: its name is also a field name.
func embeddedTypes(loaded []*packages.Package) map[string]bool {
	embedded := map[string]bool{}
	for _, pkg := range loaded {
		for _, object := range pkg.TypesInfo.Defs {
			field, ok := object.(*types.Var)
			if !ok || !field.Embedded() {
				continue
			}
			held := field.Type()
			if pointer, ok := held.(*types.Pointer); ok {
				held = pointer.Elem()
			}
			if named, ok := held.(*types.Named); ok {
				embedded[positionKey(pkg.Fset, named.Obj())] = true
			}
		}
	}
	return embedded
}

// write applies each planned edit and appends each bridge line.
func (u *unexporting) write() error {
	for file, edits := range u.edits {
		if err := rewrite(file, edits); err != nil {
			return err
		}
	}
	for directory, lines := range u.bridges {
		path := filepath.Join(directory, "export_test.go")
		held, err := os.ReadFile(path)
		if err != nil {
			held = []byte("package " + u.clause[directory] + "\n")
		}
		slices.Sort(lines)
		held = append(bytes.TrimRight(held, "\n"), []byte("\n\n"+strings.Join(lines, "\n")+"\n")...)
		if err := os.WriteFile(path, held, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// rewrite applies edits to the file at path, and renames each renamed word in the comment above its line.
func rewrite(path string, edits []edit) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	slices.SortFunc(edits, func(a, b edit) int { return b.offset - a.offset })
	words := map[string]string{}
	for _, change := range edits {
		end := change.offset + len(change.from)
		if end > len(content) || string(content[change.offset:end]) != change.from {
			return fmt.Errorf("%s:%d does not hold %s", path, change.offset, change.from)
		}
		content = slices.Concat(content[:change.offset], []byte(change.to), content[end:])
		words[change.from] = change.to
	}
	lines := strings.Split(string(content), "\n")
	for index, line := range lines {
		if comment := strings.TrimSpace(line); !strings.HasPrefix(comment, "// ") {
			continue
		}
		for from, to := range words {
			if strings.Contains(line, from) {
				lines[index] = regexp.MustCompile(`\b`+regexp.QuoteMeta(from)+`\b`).ReplaceAllString(lines[index], to)
			}
		}
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

// UnexportRoot loads the module at root and unexports its unused names.
func UnexportRoot(root string, out io.Writer) int {
	module, err := loader.LoadModule(root)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	return Unexport(module, out)
}
