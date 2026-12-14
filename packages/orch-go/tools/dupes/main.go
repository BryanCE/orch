// Command dupes fails when two functions of orch-go share a run of code: the same tokens in the same
// order, with local names ignored and member names kept. One meaning lives in one place; a second copy
// is a call to the first. Pairs that predate the gate live in dupes-baseline.json, which only shrinks:
// a new pair fails, and a pair gone from the code fails until -prune deletes its line.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// window is how many tokens in a row two functions must share to be one meaning written twice. Below
// it, shared runs are Go's own idiom: an error check, a loop header.
const window = 50

type function struct {
	file string
	name string
	from token.Pos
	to   token.Pos
}

func (f function) id() string { return f.file + ":" + f.name }

// occurrence is one function holding one window, and the source line the window starts on.
type occurrence struct {
	id   string
	line int
}

// span is the lines of one function that a pair shares with the other.
type span struct{ from, to int }

func (s span) widen(line int) span {
	if s.from == 0 || line < s.from {
		s.from = line
	}
	if line > s.to {
		s.to = line
	}
	return s
}

func main() {
	baselinePath := flag.String("baseline", "dupes-baseline.json", "the pairs that predate the gate")
	prune := flag.Bool("prune", false, "delete baseline pairs gone from the code")
	show := flag.Bool("show", false, "print every pair with the lines each side shares, and check nothing")
	flag.Parse()
	pairs, shared, err := clonePairs([]string{"internal", "cmd"})
	if err != nil {
		fail(err)
	}
	if *show {
		for _, pair := range pairs {
			first, second, _ := strings.Cut(pair, " = ")
			spans := shared[pair]
			fmt.Printf("%s L%d-%d = %s L%d-%d\n", first, spans[0].from, spans[0].to, second, spans[1].from, spans[1].to)
		}
		return
	}
	baseline, err := readBaseline(*baselinePath)
	if err != nil {
		fail(err)
	}
	now := map[string]bool{}
	for _, pair := range pairs {
		now[pair] = true
	}
	allowed := map[string]bool{}
	for _, pair := range baseline {
		allowed[pair] = true
	}
	var stale []string
	for _, pair := range baseline {
		if !now[pair] {
			stale = append(stale, pair)
		}
	}
	if *prune && len(stale) > 0 {
		kept := slices.DeleteFunc(slices.Clone(baseline), func(pair string) bool { return !now[pair] })
		if err := writeBaseline(*baselinePath, kept); err != nil {
			fail(err)
		}
		fmt.Printf("check:dupes pruned %d pairs gone from the code\n", len(stale))
		stale = nil
	}
	failed := false
	for _, pair := range pairs {
		if !allowed[pair] {
			fmt.Printf("check:dupes FAIL %s: the same code twice. Keep one, and call it from the other\n", pair)
			failed = true
		}
	}
	for _, pair := range stale {
		fmt.Printf("check:dupes FAIL %s: gone from the code; run bun run dupes:prune\n", pair)
		failed = true
	}
	if failed {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Printf("check:dupes FAIL %s\n", err)
	os.Exit(1)
}

// clonePairs is every pair of functions that share a window of tokens, as "a = b" with a before b, and
// for each pair the lines of a and of b that the shared windows start on.
func clonePairs(roots []string) ([]string, map[string][2]span, error) {
	seen := map[uint64][]occurrence{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, ".gen.go") {
				return err
			}
			return windows(filepath.ToSlash(path), seen)
		})
		if err != nil {
			return nil, nil, err
		}
	}
	found := map[string][2]span{}
	for _, holders := range seen {
		for i, a := range holders {
			for _, b := range holders[i+1:] {
				first, second := a, b
				if first.id == second.id {
					continue
				}
				if second.id < first.id {
					first, second = second, first
				}
				pair := first.id + " = " + second.id
				spans := found[pair]
				found[pair] = [2]span{spans[0].widen(first.line), spans[1].widen(second.line)}
			}
		}
	}
	pairs := make([]string, 0, len(found))
	for pair := range found {
		pairs = append(pairs, pair)
	}
	slices.Sort(pairs)
	return pairs, found, nil
}

// windows records, for each run of window tokens inside one function body of path, which function has
// it and on which line the run starts there.
func windows(path string, seen map[uint64][]occurrence) error {
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, path, source, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	var functions []function
	for _, decl := range parsed.Decls {
		declared, ok := decl.(*ast.FuncDecl)
		if !ok || declared.Body == nil {
			continue
		}
		name := declared.Name.Name
		if declared.Recv != nil && len(declared.Recv.List) == 1 {
			name = receiverName(declared.Recv.List[0].Type) + "." + name
		}
		functions = append(functions, function{file: path, name: name, from: declared.Body.Lbrace, to: declared.Body.Rbrace})
	}
	file := files.File(parsed.Pos())
	var lexer scanner.Scanner
	lexer.Init(file, source, nil, 0)
	var tokens []string
	var positions []token.Pos
	previous := token.ILLEGAL
	for {
		position, kind, _ := lexer.Scan()
		if kind == token.EOF {
			break
		}
		tokens = append(tokens, normalized(kind, previous, source, file, position))
		positions = append(positions, position)
		previous = kind
	}
	for _, fn := range functions {
		start, _ := slices.BinarySearch(positions, fn.from)
		end, _ := slices.BinarySearch(positions, fn.to)
		body := tokens[start:end]
		for i := 0; i+window <= len(body); i++ {
			hash := fnv.New64a()
			for _, part := range body[i : i+window] {
				hash.Write([]byte(part))
				hash.Write([]byte{0})
			}
			key := hash.Sum64()
			if !slices.ContainsFunc(seen[key], func(held occurrence) bool { return held.id == fn.id() }) {
				seen[key] = append(seen[key], occurrence{id: fn.id(), line: file.Line(positions[start+i])})
			}
		}
	}
	return nil
}

// normalized is a token as the comparison sees it: a local name is any name, a member name after a dot
// is itself, a literal is its kind, and the rest is the token.
func normalized(kind token.Token, previous token.Token, source []byte, file *token.File, position token.Pos) string {
	switch kind {
	case token.IDENT:
		if previous == token.PERIOD {
			offset := file.Offset(position)
			end := offset
			for end < len(source) && (source[end] == '_' || source[end] >= 'a' && source[end] <= 'z' || source[end] >= 'A' && source[end] <= 'Z' || source[end] >= '0' && source[end] <= '9' || source[end] >= 0x80) {
				end++
			}
			return string(source[offset:end])
		}
		return "name"
	case token.STRING, token.CHAR, token.INT, token.FLOAT, token.IMAG:
		return kind.String()
	default:
		return kind.String()
	}
}

func receiverName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return receiverName(typed.X)
	case *ast.IndexExpr:
		return receiverName(typed.X)
	case *ast.IndexListExpr:
		return receiverName(typed.X)
	case *ast.Ident:
		return typed.Name
	}
	return "?"
}

func readBaseline(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pairs []string
	if err := json.Unmarshal(data, &pairs); err != nil {
		return nil, fmt.Errorf("%s must be a JSON array of \"a = b\" strings: %w", path, err)
	}
	return pairs, nil
}

func writeBaseline(path string, pairs []string) error {
	data, err := json.MarshalIndent(pairs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
