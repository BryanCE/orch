// Command seams fails when a command writes its output around the one place commands write it.
//
// Every command under internal/commands writes what it shows through commands.Stdout. That one variable is the
// seam a test replaces to read a command's output, and the only place the output can be redirected. A write
// to os.Stdout, or a bare fmt.Print, goes around it: the command still works in a terminal and its output
// is invisible to every test. Each such write is reported at its file and line.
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

// commandsDir is the directory whose files must write through the seam.
const commandsDir = "internal/commands"

// printers are the fmt functions that write to os.Stdout without naming it.
var printers = []string{"Print", "Printf", "Println"}

// writers are the functions whose first argument is where they write.
var writers = map[string][]string{
	"fmt": {"Fprint", "Fprintf", "Fprintln"},
	"io":  {"WriteString"},
}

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
	fmt.Println("check:seams ok: every command writes through commands.Stdout")
}

// check returns one line for each write under root's commands directory that goes around the seam.
func check(root string) ([]string, error) {
	var failures []string
	err := filepath.WalkDir(filepath.Join(root, commandsDir), func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		found, err := bypasses(file)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		for _, bypass := range found {
			failures = append(failures, fmt.Sprintf("%s:%d %s writes around commands.Stdout", filepath.ToSlash(relative), bypass.line, bypass.what))
		}
		return nil
	})
	slices.Sort(failures)
	return failures, err
}

// bypass is one write that goes around the seam.
type bypass struct {
	line int
	what string
}

// bypasses returns the writes in one file that go around the seam.
func bypasses(file string) ([]bypass, error) {
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, file, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var found []bypass
	ast.Inspect(parsed, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}
		if what := bypassOf(call); what != "" {
			found = append(found, bypass{line: files.Position(call.Pos()).Line, what: what})
		}
		return true
	})
	return found, nil
}

// bypassOf names the write a call makes around the seam, or returns "" when it makes none.
func bypassOf(call *ast.CallExpr) string {
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return ""
	}
	name := selector.Sel.Name
	if isStdout(selector.X) && strings.HasPrefix(name, "Write") {
		return "os.Stdout." + name
	}
	receiver, isIdent := selector.X.(*ast.Ident)
	if !isIdent {
		return ""
	}
	if receiver.Name == "fmt" && slices.Contains(printers, name) {
		return "fmt." + name
	}
	if slices.Contains(writers[receiver.Name], name) && len(call.Args) > 0 && isStdout(call.Args[0]) {
		return receiver.Name + "." + name + "(os.Stdout, ...)"
	}
	return ""
}

// isStdout reports whether an expression is os.Stdout.
func isStdout(expression ast.Expr) bool {
	selector, isSelector := expression.(*ast.SelectorExpr)
	if !isSelector || selector.Sel.Name != "Stdout" {
		return false
	}
	receiver, isIdent := selector.X.(*ast.Ident)
	return isIdent && receiver.Name == "os"
}
