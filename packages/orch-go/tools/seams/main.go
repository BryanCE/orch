// Command seams fails when code reaches the machine around the seam its root hands it.
//
// A command writes through the out it is given, and orchd reads its environment through the
// machine.Facts that cmd/orchd builds. A write to os.Stdout, a bare fmt.Print, an os.Getenv inside the
// daemon or a package-level output works in a terminal and hides from every test. Each rule names the
// directories it holds and the calls it refuses there; a later slice of the work adds a row.
//
// Handing os.Stdout to something that is not a write of the command's output stays allowed: a child
// process's stdout, a terminal size read, a stream served over stdio.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
)

// rule is one seam: the directories it holds, the shell files it leaves alone, and what it refuses.
type rule struct {
	dirs    []string
	shells  []string
	refused func(node ast.Node) (string, ast.Node)
	seam    string
}

// testSupport are the packages that stand up a whole orchd or a child process for tests: test roots.
var testSupport = []string{"internal/daemon/server/servertest/", "internal/processidentity/processtest/"}

var rules = []rule{
	{dirs: []string{"internal"}, refused: writeAroundOut, seam: "the out its caller passes"},
	{dirs: []string{"internal"}, shells: append([]string{"internal/machine/"}, testSupport...), refused: machineRead, seam: "machine.Facts"},
	{dirs: []string{"internal"}, shells: append([]string{"internal/run/", "internal/pty/"}, testSupport...), refused: processStart, seam: "the runner its root passes"},
	{dirs: []string{"internal"}, shells: testSupport, refused: rootContext, seam: "the caller's ctx"},
	{dirs: []string{"internal"}, refused: globalOutput, seam: "an out its caller passes"},
}

// printers are the fmt functions that write to os.Stdout without naming it.
var printers = []string{"Print", "Printf", "Println"}

// writers are the functions whose first argument is where they write.
var writers = map[string][]string{
	"fmt": {"Fprint", "Fprintf", "Fprintln"},
	"io":  {"WriteString"},
}

// machineReads are the functions that read the machine; machine.Facts carries each one.
var machineReads = map[string][]string{"os": {"Getenv", "LookupEnv", "Environ", "Hostname"}, "time": {"Now", "Since"}}

func main() {
	failures, err := check(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:seams", err)
		os.Exit(1)
	}
	for _, failure := range failures {
		fmt.Println("check:seams FAIL " + failure)
	}
	if len(failures) > 0 {
		gate.Explain(os.Stdout, "seams", gate.CheckSeams)
		os.Exit(1)
	}
	fmt.Println("check:seams ok: commands write through out, orchd reads the machine through machine.Facts")
}

// check returns one line for each node under root that one rule refuses.
func check(root string) ([]string, error) {
	var failures []string
	for _, each := range rules {
		for _, dir := range each.dirs {
			found, err := refusedIn(root, dir, each)
			if err != nil {
				return nil, err
			}
			failures = append(failures, found...)
		}
	}
	slices.Sort(failures)
	return slices.Compact(failures), nil
}

// refusedIn is one line for each node in dir's shipped Go files that the rule refuses.
func refusedIn(root, dir string, each rule) ([]string, error) {
	var failures []string
	err := filepath.WalkDir(filepath.Join(root, dir), func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		if isShell(filepath.ToSlash(relative), each.shells) {
			return nil
		}
		files := token.NewFileSet()
		parsed, err := parser.ParseFile(files, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			if what, at := each.refused(node); what != "" {
				failures = append(failures, fmt.Sprintf("%s:%d %s goes around %s", filepath.ToSlash(relative), files.Position(at.Pos()).Line, what, each.seam))
			}
			return true
		})
		return nil
	})
	return failures, err
}

// writeAroundOut names the write a call makes around the command's out, or returns "".
func writeAroundOut(node ast.Node) (string, ast.Node) {
	return writeOf(node), node
}

// writeOf names the write a call makes around the command's out, or returns "".
func writeOf(node ast.Node) string {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return ""
	}
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return ""
	}
	name := selector.Sel.Name
	if isPackageMember(selector.X, "os", "Stdout") && strings.HasPrefix(name, "Write") {
		return "os.Stdout." + name
	}
	receiver, isIdent := selector.X.(*ast.Ident)
	if !isIdent {
		return ""
	}
	if receiver.Name == "fmt" && slices.Contains(printers, name) {
		return "fmt." + name
	}
	if slices.Contains(writers[receiver.Name], name) && len(call.Args) > 0 && isPackageMember(call.Args[0], "os", "Stdout") {
		return receiver.Name + "." + name + "(os.Stdout, ...)"
	}
	return ""
}

// machineRead names the os read of the machine a call makes, or returns "".
func machineRead(node ast.Node) (string, ast.Node) {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return "", node
	}
	for pkg, names := range machineReads {
		for _, name := range names {
			if isPackageMember(call.Fun, pkg, name) {
				return pkg + "." + name, node
			}
		}
	}
	return "", node
}

// processStart names the exec call that starts a process, or returns "".
func processStart(node ast.Node) (string, ast.Node) {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return "", node
	}
	for _, name := range []string{"Command", "CommandContext"} {
		if isPackageMember(call.Fun, "exec", name) {
			return "exec." + name, node
		}
	}
	return "", node
}

// rootContext names a context made from nothing below main, or returns "".
func rootContext(node ast.Node) (string, ast.Node) {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return "", node
	}
	for _, name := range []string{"Background", "TODO"} {
		if isPackageMember(call.Fun, "context", name) {
			return "context." + name, node
		}
	}
	return "", node
}

// isShell reports whether a file sits in one of the shell directories a rule leaves alone.
func isShell(file string, shells []string) bool {
	for _, shell := range shells {
		if strings.HasPrefix(file, shell) {
			return true
		}
	}
	return false
}

// globalOutput names a package-level variable built with output.New, or returns "".
func globalOutput(node ast.Node) (string, ast.Node) {
	file, isFile := node.(*ast.File)
	if !isFile {
		return "", node
	}
	for _, declaration := range file.Decls {
		general, isGeneral := declaration.(*ast.GenDecl)
		if !isGeneral || general.Tok != token.VAR {
			continue
		}
		for _, spec := range general.Specs {
			if name := outputVariable(spec.(*ast.ValueSpec)); name != "" {
				return "the package variable " + name + " = output.New(...)", spec
			}
		}
	}
	return "", node
}

// outputVariable is the name a var spec gives an output.New value, or "".
func outputVariable(spec *ast.ValueSpec) string {
	for index, value := range spec.Values {
		call, isCall := value.(*ast.CallExpr)
		if isCall && isPackageMember(call.Fun, "output", "New") && index < len(spec.Names) {
			return spec.Names[index].Name
		}
	}
	return ""
}

// isPackageMember reports whether an expression is pkg.name.
func isPackageMember(expression ast.Expr, pkg, name string) bool {
	selector, isSelector := expression.(*ast.SelectorExpr)
	if !isSelector || selector.Sel.Name != name {
		return false
	}
	receiver, isIdent := selector.X.(*ast.Ident)
	return isIdent && receiver.Name == pkg
}
