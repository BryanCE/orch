// Command dupes fails when two functions of orch-go share a run of code: the same tokens in the same
// order, with local names ignored and member names kept. One meaning lives in one place; a second copy
// is a call to the first. Pairs that predate the gate live in dupes-baseline.json, which only shrinks:
// a new pair fails, and a pair gone from the code fails until -prune deletes its line.
package main

import (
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

	"github.com/BryanCE/orch/packages/orch-go/tools/baseline"
	"github.com/BryanCE/orch/packages/orch-go/tools/gate"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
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
		printPairSpans(pairs, shared)
		return
	}
	held, err := baseline.Read(*baselinePath, `"a = b"`)
	if err != nil {
		fail(err)
	}
	now := makePairSet(pairs)
	stale := findGonePairs(held, now)
	if *prune && len(stale) > 0 {
		if err := pruneGonePairs(*baselinePath, held, now); err != nil {
			fail(err)
		}
		fmt.Printf("check:dupes pruned %d pairs gone from the code\n", len(stale))
		stale = nil
	}
	copied := reportCopiedPairs(pairs, held)
	if copied {
		gate.Explain(os.Stdout, "dupes", gate.CheckDupes)
	}
	for _, pair := range stale {
		fmt.Printf("check:dupes FAIL %s: gone from the code; run bun run dupes:prune\n", pair)
	}
	if copied || len(stale) > 0 {
		os.Exit(1)
	}
}

// printPairSpans prints each pair with the lines each side shares.
func printPairSpans(pairs []string, shared map[string][2]span) {
	for _, pair := range pairs {
		first, second, _ := strings.Cut(pair, " = ")
		spans := shared[pair]
		fmt.Printf("%s L%d-%d = %s L%d-%d\n", first, spans[0].from, spans[0].to, second, spans[1].from, spans[1].to)
	}
}

// makePairSet is the set of pairs found in the code now.
func makePairSet(pairs []string) map[string]bool {
	now := map[string]bool{}
	for _, pair := range pairs {
		now[pair] = true
	}
	return now
}

// findGonePairs lists the baseline pairs that are no longer in the code.
func findGonePairs(held []string, now map[string]bool) []string {
	var stale []string
	for _, pair := range held {
		if !now[pair] {
			stale = append(stale, pair)
		}
	}
	return stale
}

// pruneGonePairs rewrites the baseline without the pairs that are no longer in the code.
func pruneGonePairs(path string, held []string, now map[string]bool) error {
	kept := slices.DeleteFunc(slices.Clone(held), func(pair string) bool { return !now[pair] })
	return baseline.Write(path, kept)
}

// reportCopiedPairs prints each pair in the code that the baseline does not allow, and reports whether any.
func reportCopiedPairs(pairs []string, held []string) bool {
	allowed := map[string]bool{}
	for _, pair := range held {
		allowed[pair] = true
	}
	copied := false
	for _, pair := range pairs {
		if !allowed[pair] {
			fmt.Printf("check:dupes FAIL %s: the same code twice\n", pair)
			copied = true
		}
	}
	return copied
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
			if err != nil || entry.IsDir() || !loader.HandWritten(path) {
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
	functions := collectDeclaredFunctions(path, parsed)
	file := files.File(parsed.Pos())
	tokens, positions := scanSourceTokens(source, file)
	for _, fn := range functions {
		start, _ := slices.BinarySearch(positions, fn.from)
		end, _ := slices.BinarySearch(positions, fn.to)
		recordSharedWindows(seen, fn, file, tokens[start:end], positions[start:])
	}
	return nil
}

// collectDeclaredFunctions lists the functions and methods with a body that parsed declares in path.
func collectDeclaredFunctions(path string, parsed *ast.File) []function {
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
	return functions
}

// scanSourceTokens returns the normalized token of each token in source, and where each one starts.
func scanSourceTokens(source []byte, file *token.File) ([]string, []token.Pos) {
	var lexer scanner.Scanner
	lexer.Init(file, source, nil, 0)
	var tokens, literals []string
	var positions []token.Pos
	previous := token.ILLEGAL
	for {
		position, kind, literal := lexer.Scan()
		if kind == token.EOF {
			break
		}
		tokens = append(tokens, normalized(kind, previous, source, file, position))
		literals = append(literals, literal)
		positions = append(positions, position)
		previous = kind
	}
	return foldErrorChecks(tokens, literals, positions)
}

// foldErrorChecks turns each `if err != nil { return ... }` block into one token. The error check is Go's
// idiom, so a chain of them is no shared meaning; the calls between the checks still count.
func foldErrorChecks(tokens, literals []string, positions []token.Pos) ([]string, []token.Pos) {
	var keptTokens []string
	var keptPositions []token.Pos
	for i := 0; i < len(tokens); i++ {
		if end, ok := errorCheckEnd(tokens, literals, i); ok {
			keptTokens = append(keptTokens, "errcheck")
			keptPositions = append(keptPositions, positions[i])
			i = end
			continue
		}
		keptTokens = append(keptTokens, tokens[i])
		keptPositions = append(keptPositions, positions[i])
	}
	return keptTokens, keptPositions
}

// errorCheckEnd is the index of the brace that closes the error check starting at i.
func errorCheckEnd(tokens, literals []string, i int) (int, bool) {
	head := []string{"if", "name", "!=", "name", "{", "return"}
	if i+len(head) > len(tokens) || !slices.Equal(tokens[i:i+len(head)], head) || literals[i+1] != "err" || literals[i+3] != "nil" {
		return 0, false
	}
	depth := 0
	for j := i + 4; j < len(tokens); j++ {
		switch tokens[j] {
		case "{":
			depth++
		case "}":
			depth--
			if depth == 0 {
				return j, true
			}
		}
	}
	return 0, false
}

// recordSharedWindows records each window of body under fn, once per function, with the line it starts on.
// positions holds the start of each token of body.
func recordSharedWindows(seen map[uint64][]occurrence, fn function, file *token.File, body []string, positions []token.Pos) {
	for i := 0; i+window <= len(body); i++ {
		key := hashTokenWindow(body[i : i+window])
		if !slices.ContainsFunc(seen[key], func(held occurrence) bool { return held.id == fn.id() }) {
			seen[key] = append(seen[key], occurrence{id: fn.id(), line: file.Line(positions[i])})
		}
	}
}

// hashTokenWindow is the FNV-64a hash of a run of normalized tokens, each one terminated by a zero byte.
func hashTokenWindow(run []string) uint64 {
	hash := fnv.New64a()
	for _, part := range run {
		hash.Write([]byte(part))
		hash.Write([]byte{0})
	}
	return hash.Sum64()
}

// normalized is a token as the comparison sees it: a local name is any name, a member name after a dot
// is itself, a literal is its kind, and the rest is the token.
func normalized(kind token.Token, previous token.Token, source []byte, file *token.File, position token.Pos) string {
	if kind != token.IDENT {
		return kind.String()
	}
	if previous != token.PERIOD {
		return "name"
	}
	offset := file.Offset(position)
	end := offset
	for end < len(source) && (source[end] == '_' || source[end] >= 'a' && source[end] <= 'z' || source[end] >= 'A' && source[end] <= 'Z' || source[end] >= '0' && source[end] <= '9' || source[end] >= 0x80) {
		end++
	}
	return string(source[offset:end])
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
