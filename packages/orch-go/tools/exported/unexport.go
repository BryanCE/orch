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
	// scope is the innermost scope at the identifier, and pos its position there.
	scope *types.Scope
	pos   token.Pos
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
	planned map[string]bool
	inField map[string]bool
	reach   reach
	named   map[string]bool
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
	return unexportUsable(module, map[string]bool{}, out)
}

// unexportUsable is Unexport, with each name in mentioned kept as it is.
func unexportUsable(module loader.Module, mentioned map[string]bool, out io.Writer) int {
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
		planned: map[string]bool{},
		inField: embeddedTypes(module.All),
		reach:   reachOf(module.All),
		named:   interfaceMethodNames(module.All),
		edits:   map[string][]edit{},
		bridges: map[string][]string{},
		clause:  map[string]string{},
		skipped: map[string]int{},
	}
	for _, declaration := range declarations {
		if declaration.name.class != unusedOutside || mentioned[declaration.object.Name()] {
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
	if distinct(found) < 2 {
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
	u.planned[plannedKey(object, directory, to)] = true
	seen := map[string]bool{}
	for _, at := range found {
		position := fmt.Sprintf("%s:%d", at.file, at.offset)
		if !at.external && !seen[position] {
			seen[position] = true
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
	case u.planned[plannedKey(object, directory, to)] || u.taken(declaration, to):
		return "its unexported form is taken where it is used"
	case u.inField[declaration.key] || u.inField[directory+" "+object.Name()]:
		return "a struct embeds it"
	}
	return u.memberRefusal(declaration)
}

// requiredExports reports whether Go needs a declaration exported: an interface method, a method that
// satisfies an interface, a field that reflection reads, or a type a struct embeds. The guard counts none of them.
func requiredExports(module loader.Module) func(declared) bool {
	probe := unexporting{fset: module.All[0].Fset, inField: embeddedTypes(module.All), reach: reachOf(module.All), named: interfaceMethodNames(module.All)}
	return func(declaration declared) bool {
		directory := filepath.Dir(probe.fset.Position(declaration.object.Pos()).Filename)
		embedded := probe.inField[declaration.key] || probe.inField[directory+" "+declaration.object.Name()]
		return embedded || probe.memberRefusal(declaration) != ""
	}
}

// taken reports whether the name to already means something where declaration is declared or used: in a
// scope around one of its identifiers, or among the fields and methods of its receiver.
func (u *unexporting) taken(declaration declared, to string) bool {
	if field, isField := declaration.object.(*types.Var); isField && field.IsField() {
		return fieldTaken(field, declaration.name.label, to)
	}
	if receiver := receiverOf(declaration.object); receiver != nil {
		member, _, _ := types.LookupFieldOrMethod(receiver, true, declaration.object.Pkg(), to)
		return member != nil
	}
	for _, at := range u.sites[declaration.key] {
		if at.scope == nil {
			return true
		}
		if _, held := at.scope.LookupParent(to, at.pos); held != nil {
			return true
		}
	}
	return false
}

// fieldTaken reports whether the struct that declares field, named first in label ("<type>.<field>"), already
// has a field or method called to. A field is read after a dot, so no local name can clash with it.
func fieldTaken(field *types.Var, label string, to string) bool {
	owner, _, _ := strings.Cut(label, ".")
	typeName, isType := field.Pkg().Scope().Lookup(owner).(*types.TypeName)
	if !isType {
		return true
	}
	member, _, _ := types.LookupFieldOrMethod(types.NewPointer(typeName.Type()), true, field.Pkg(), to)
	return member != nil
}

// receiverOf is the receiver type of a method, or nil for any other object.
func receiverOf(object types.Object) types.Type {
	function, ok := object.(*types.Func)
	if !ok {
		return nil
	}
	signature, ok := function.Type().(*types.Signature)
	if !ok || signature.Recv() == nil {
		return nil
	}
	return signature.Recv().Type()
}

// plannedKey names the place a new name takes: the package for a package-level name, the receiver for a method.
func plannedKey(object types.Object, directory string, to string) string {
	if receiver := receiverOf(object); receiver != nil {
		return directory + " " + types.TypeString(receiver, nil) + "." + to
	}
	return directory + " " + to
}

// distinct counts the identifiers in found, one per position.
func distinct(found []site) int {
	seen := map[string]bool{}
	for _, at := range found {
		seen[fmt.Sprintf("%s:%d", at.file, at.offset)] = true
	}
	return len(seen)
}

// memberRefusal is why a struct field or a method keeps its name, or "" for any other declaration.
func (u *unexporting) memberRefusal(declaration declared) string {
	switch typed := declaration.object.(type) {
	case *types.Var:
		if typed.IsField() && u.reach.fieldReflected(u.fset, typed) {
			return "reflection reads its struct"
		}
	case *types.Func:
		if receiverOf(typed) == nil {
			return ""
		}
		if declaration.parent != nil {
			return "it is an interface method"
		}
		if declaration.implements || duckTyped(typed.Name()) || u.named[typed.Name()] {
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

// sitesOf is, for each wanted declaration key, every identifier that declares or refers to it, once per
// variant of its package.
func sitesOf(loaded []*packages.Package, wanted map[string]bool) map[string][]site {
	found := map[string][]site{}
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
			found[key] = append(found[key], site{
				file: position.Filename, offset: position.Offset, external: external,
				scope: pkg.Types.Scope().Innermost(identifier.Pos()), pos: identifier.Pos(),
			})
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

// interfaceMethodNames is the name of each method of each interface the module's own code declares. A
// generic interface is satisfied by instances the load cannot enumerate, so a method of one of these names
// keeps its name.
func interfaceMethodNames(loaded []*packages.Package) map[string]bool {
	names := map[string]bool{}
	for _, pkg := range loaded {
		for _, held := range pkg.TypesInfo.Types {
			shape, ok := held.Type.(*types.Interface)
			if !ok {
				continue
			}
			for index := range shape.NumMethods() {
				names[shape.Method(index).Name()] = true
			}
		}
	}
	return names
}

// embeddedTypes is the key of each type a struct embeds, and "<folder> <name>" of each embedded field: an
// embedded type's name is also a field name.
func embeddedTypes(loaded []*packages.Package) map[string]bool {
	embedded := map[string]bool{}
	for _, pkg := range loaded {
		for identifier, object := range pkg.TypesInfo.Defs {
			field, ok := object.(*types.Var)
			if !ok || !field.Embedded() {
				continue
			}
			embedded[filepath.Dir(pkg.Fset.Position(identifier.Pos()).Filename)+" "+field.Name()] = true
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

// UnexportRoot loads the module at root and unexports its unused names. A package that does not type-check
// is left out, and so is each name its files mention: their references cannot be read yet.
func UnexportRoot(root string, out io.Writer) int {
	module, broken, err := loader.LoadUsable(root)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	mentioned, err := wordsOf(broken)
	if err != nil {
		gate.Say(out, "check:exported FAIL %v\n", err)
		return 1
	}
	return unexportUsable(module, mentioned, out)
}

// wordsOf is each identifier-like word in files.
func wordsOf(files []string) (map[string]bool, error) {
	words := map[string]bool{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		for _, word := range regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`).FindAllString(string(text), -1) {
			words[word] = true
		}
	}
	return words, nil
}
