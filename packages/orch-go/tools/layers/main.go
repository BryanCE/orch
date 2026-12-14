// Command layers fails when client code loads server code, or server code loads the CLI. Client code is
// the client files and the shared packages they reach through imports. Each import that breaks the rule is
// reported once, at the file that makes it. The CLI is a client of orchd: it parses, calls orchd over RPC
// and prints, and orchd never links the CLI. Everything that touches an agent, a plexer, a process, the
// store or an agent's files belongs in orchd. Loads that predate the gate live in layers-baseline.json,
// which only shrinks: a new load fails, and a load gone from the code fails until -prune deletes its line.
//
// A file takes the layer of its most specific entry: a file entry beats a directory entry, and between
// directory entries the longest one wins. A package is server code when a server directory entry covers
// it or when it holds a server file, because importing a package links every file in it.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// serverEntries are the modules only orchd may load. A directory entry covers everything under it, and
// an entry ending in .go is one file.
var serverEntries = []string{
	"internal/daemon/server",
	"internal/store",
	"internal/presence",
	"internal/backends",
	"internal/adapters",
	"internal/acp",
	"internal/control",
	"internal/pty",
	"internal/hosts",
	"internal/worktrees",
	"internal/entities",
	"internal/processidentity",
	"internal/processplace",
	"internal/localprocess",
	"internal/session",
	"internal/queue",
	"internal/policy/authority",
	"internal/grants/registry",
	"internal/grants/orch",
	"cmd/orchd",
	"cmd/orch-ding",
	"internal/agent/drive-state.go",
	"internal/agent/read.go",
	"internal/notify/sinks",
	"internal/identity/self.go",
	"internal/grants/store.go",
	"internal/grants/origin.go",
	"internal/grants/garm/index.go",
}

// clientEntries are the clients of orchd. Their files load no server code.
var clientEntries = []string{
	"internal/commands",
	"internal/cli",
	"internal/extensions",
	"internal/agent",
	"cmd/orch",
}

// cliEntries are the client entries that make up the CLI. Server code loads none of them: orchd must not link
// the CLI. The harness-side clients, internal/extensions and internal/agent, hold each harness's vocabulary,
// which the server's adapters read by design.
var cliEntries = []string{"internal/commands", "internal/cli", "cmd/orch"}

// isCLI is whether a package is part of the CLI.
func isCLI(dir string) bool {
	return slices.ContainsFunc(cliEntries, func(entry string) bool { return covers(entry, dir) })
}

// scannedRoots are the directories whose non-test Go files make up the module's code.
var scannedRoots = []string{"cmd", "internal"}

// layer is the side of the rule a file belongs to.
type layer int

const (
	shared layer = iota
	client
	server
)

// options are the flags of one run.
type options struct {
	// baseline is the baseline file, relative to the module root unless absolute.
	baseline string
	// prune deletes baseline loads gone from the code.
	prune bool
	// initialize writes the baseline from the current loads, and only when the file does not exist.
	initialize bool
}

// sourceFile is one non-test Go file: its slash path from the module root, its package directory, and
// the in-module package directories it imports, sorted and unique.
type sourceFile struct {
	rel     string
	dir     string
	imports []string
}

// graph is the package import graph: each package's in-module imports and the layer of each package.
type graph struct {
	imports map[string][]string
	layer   map[string]layer
}

// load is one import that breaks the rule. A forward load is an import of server code by client code, or by
// a shared package that client code reaches. A reverse load is server code importing client code.
type load struct {
	// file is the slash path of the file that makes the import.
	file string
	// pkg is the package the file imports.
	pkg string
	// reverse is true when file is server code and pkg is part of the CLI.
	reverse bool
	// origin is the client file that reaches file, and is empty when file is client code or the load is reverse.
	origin string
	// chain is the packages from the first import of origin down to the package of file, empty without an origin.
	chain []string
}

// reach is how client code reaches a shared package: the client file it hangs off and the packages from that
// file's import down to it.
type reach struct {
	origin string
	chain  []string
}

// line is the load as the baseline spells it.
func (l load) line() string { return l.file + " -> " + l.pkg }

// failure is the finding for the load, without the check:layers FAIL prefix.
func (l load) failure() string {
	switch {
	case l.reverse:
		return l.line() + ": server code loads the CLI"
	case l.origin == "":
		return l.line() + ": client code loads server code"
	default:
		return l.line() + ": client code loads server code, reached from " + l.origin + " via " + strings.Join(l.chain, " -> ")
	}
}

func main() {
	baseline := flag.String("baseline", "layers-baseline.json", "the loads that predate the gate")
	prune := flag.Bool("prune", false, "delete baseline loads gone from the code")
	initialize := flag.Bool("init", false, "write the baseline from the current loads, when the file does not exist")
	flag.Parse()
	os.Exit(check(".", options{baseline: *baseline, prune: *prune, initialize: *initialize}, os.Stdout))
}

// check runs the layers gate on the module at root, writes its findings to out, and returns the exit code.
func check(root string, opts options, out io.Writer) int {
	module, err := modulePath(root)
	if err != nil {
		return failWith(out, err)
	}
	files, err := scan(root, module)
	if err != nil {
		return failWith(out, err)
	}
	found := loads(files, buildGraph(files))
	current := make([]string, 0, len(found))
	byLine := make(map[string]load, len(found))
	for _, l := range found {
		current = append(current, l.line())
		byLine[l.line()] = l
	}
	baselinePath := opts.baseline
	if !filepath.IsAbs(baselinePath) {
		baselinePath = filepath.Join(root, baselinePath)
	}
	if opts.initialize {
		return initBaseline(baselinePath, opts.baseline, current, out)
	}
	baseline, err := readBaseline(baselinePath)
	if err != nil {
		return failWith(out, err)
	}
	added, stale := ratchet(current, baseline)
	if opts.prune && len(stale) > 0 {
		kept := slices.DeleteFunc(slices.Clone(baseline), func(line string) bool { return slices.Contains(stale, line) })
		if err := writeBaseline(baselinePath, kept); err != nil {
			return failWith(out, err)
		}
		fmt.Fprintf(out, "check:layers pruned %d loads gone from the code\n", len(stale))
		stale = nil
	}
	for _, line := range added {
		fmt.Fprintf(out, "check:layers FAIL %s\n", byLine[line].failure())
	}
	for _, line := range stale {
		fmt.Fprintf(out, "check:layers FAIL %s: gone from the code; run go run ./tools/layers -prune\n", line)
	}
	if len(added) > 0 {
		fmt.Fprintln(out, "Rule 21: the CLI is a client. Move this code into orchd behind an RPC, or into shared if it does no I/O on an agent. Never add it to the baseline.")
	}
	if len(added) > 0 || len(stale) > 0 {
		return 1
	}
	fmt.Fprintf(out, "check:layers ok: %d files, %d baseline loads left\n", len(files), len(current))
	return 0
}

// failWith reports err as a failed check and returns the exit code.
func failWith(out io.Writer, err error) int {
	fmt.Fprintf(out, "check:layers FAIL %s\n", err)
	return 1
}

// initBaseline writes the current loads as the baseline, and refuses when the file already exists.
func initBaseline(baselinePath, name string, current []string, out io.Writer) int {
	_, err := os.Stat(baselinePath)
	if err == nil {
		fmt.Fprintf(out, "check:layers FAIL %s already exists; delete it before -init writes it again\n", name)
		return 1
	}
	if !os.IsNotExist(err) {
		return failWith(out, err)
	}
	lines := slices.Clone(current)
	slices.Sort(lines)
	if err := writeBaseline(baselinePath, lines); err != nil {
		return failWith(out, err)
	}
	fmt.Fprintf(out, "check:layers wrote %d loads to %s\n", len(lines), name)
	return 0
}

// modulePath reads the module path from the go.mod under root.
func modulePath(root string) (string, error) {
	goMod := filepath.Join(root, "go.mod")
	data, err := os.ReadFile(goMod)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), "\"`"), nil
		}
	}
	return "", fmt.Errorf("%s has no module line", goMod)
}

// scan parses the imports of every non-test Go file under the scanned roots.
func scan(root, module string) ([]sourceFile, error) {
	var files []sourceFile
	for _, top := range scannedRoots {
		scanRoot := filepath.Join(root, top)
		if _, err := os.Stat(scanRoot); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		err := filepath.WalkDir(scanRoot, func(filePath string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, filePath)
			if err != nil {
				return err
			}
			parsed, err := parseImports(filePath, module, filepath.ToSlash(rel))
			if err != nil {
				return err
			}
			files = append(files, parsed)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// parseImports reads the imports of one Go file, keeping those inside the module as package directories.
func parseImports(filePath, module, rel string) (sourceFile, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ImportsOnly)
	if err != nil {
		return sourceFile{}, err
	}
	seen := map[string]bool{}
	var imports []string
	for _, spec := range parsed.Imports {
		target, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return sourceFile{}, err
		}
		dir, inModule := strings.CutPrefix(target, module+"/")
		if !inModule || seen[dir] {
			continue
		}
		seen[dir] = true
		imports = append(imports, dir)
	}
	slices.Sort(imports)
	return sourceFile{rel: rel, dir: path.Dir(rel), imports: imports}, nil
}

// covers reports whether the directory entry covers dir, itself or anything under it.
func covers(entry, dir string) bool {
	return dir == entry || strings.HasPrefix(dir, entry+"/")
}

// dirLayer is the layer of the longest directory entry covering dir, or shared when none does.
func dirLayer(dir string) layer {
	best, result := "", shared
	for _, entry := range serverEntries {
		if covers(entry, dir) && len(entry) > len(best) {
			best, result = entry, server
		}
	}
	for _, entry := range clientEntries {
		if covers(entry, dir) && len(entry) > len(best) {
			best, result = entry, client
		}
	}
	return result
}

// fileLayer is the layer of a file: a file entry for it when one exists, otherwise its directory's layer.
func fileLayer(rel string) layer {
	if slices.Contains(serverEntries, rel) {
		return server
	}
	if slices.Contains(clientEntries, rel) {
		return client
	}
	return dirLayer(path.Dir(rel))
}

// serverPackage reports whether a server directory entry covers dir, or a file of dir is server code.
func serverPackage(dir string, files []sourceFile) bool {
	for _, entry := range serverEntries {
		if covers(entry, dir) {
			return true
		}
	}
	for _, file := range files {
		if file.dir == dir && fileLayer(file.rel) == server {
			return true
		}
	}
	return false
}

// packageLayer is the layer of a package: server when serverPackage says so, client when a client directory
// entry covers it or it holds a client file, and shared otherwise.
func packageLayer(dir string, files []sourceFile) layer {
	if serverPackage(dir, files) {
		return server
	}
	if dirLayer(dir) == client {
		return client
	}
	for _, file := range files {
		if file.dir == dir && fileLayer(file.rel) == client {
			return client
		}
	}
	return shared
}

// buildGraph joins the files' imports into the package graph and gives every package its layer.
func buildGraph(files []sourceFile) graph {
	g := graph{imports: map[string][]string{}, layer: map[string]layer{}}
	mark := func(dir string) {
		if _, done := g.layer[dir]; !done {
			g.layer[dir] = packageLayer(dir, files)
		}
	}
	for _, file := range files {
		mark(file.dir)
		g.imports[file.dir] = append(g.imports[file.dir], file.imports...)
		for _, imported := range file.imports {
			mark(imported)
		}
	}
	for dir, list := range g.imports {
		slices.Sort(list)
		g.imports[dir] = slices.Compact(list)
	}
	return g
}

// loads is every import that breaks the rule, sorted by line. Client code, and the shared packages client
// code reaches, load server code. Server code loads client code.
func loads(files []sourceFile, g graph) []load {
	reached := reachable(files, g)
	var found []load
	for _, file := range files {
		switch fileLayer(file.rel) {
		case server:
			for _, imported := range file.imports {
				if isCLI(imported) {
					found = append(found, load{file: file.rel, pkg: imported, reverse: true})
				}
			}
		case client:
			found = append(found, forwardLoads(file, g, "", nil)...)
		case shared:
			if r, ok := reached[file.dir]; ok {
				found = append(found, forwardLoads(file, g, r.origin, r.chain)...)
			}
		}
	}
	slices.SortFunc(found, func(a, b load) int { return cmp.Compare(a.line(), b.line()) })
	return found
}

// forwardLoads lists the server packages that file imports. origin and chain say how client code reaches
// file, and are empty when file is client code.
func forwardLoads(file sourceFile, g graph, origin string, chain []string) []load {
	var found []load
	for _, imported := range file.imports {
		if g.layer[imported] == server {
			found = append(found, load{file: file.rel, pkg: imported, origin: origin, chain: chain})
		}
	}
	return found
}

// reachable maps each shared package that client code reaches to the client file it hangs off and the chain of
// packages to it. The search follows imports and never enters a server package. It takes the shortest chain,
// and where two client files tie, the earlier one in scan order.
func reachable(files []sourceFile, g graph) map[string]reach {
	found := map[string]reach{}
	var queue []string
	for _, file := range files {
		if fileLayer(file.rel) != client {
			continue
		}
		for _, imported := range file.imports {
			if g.layer[imported] == server {
				continue
			}
			if _, seen := found[imported]; !seen {
				found[imported] = reach{origin: file.rel, chain: []string{imported}}
				queue = append(queue, imported)
			}
		}
	}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]
		for _, next := range g.imports[dir] {
			if g.layer[next] == server {
				continue
			}
			if _, seen := found[next]; !seen {
				here := found[dir]
				found[next] = reach{origin: here.origin, chain: append(slices.Clone(here.chain), next)}
				queue = append(queue, next)
			}
		}
	}
	return found
}

// ratchet splits the current loads into those not in the baseline and the baseline loads no longer in the code.
func ratchet(current, baseline []string) (added, stale []string) {
	for _, line := range current {
		if !slices.Contains(baseline, line) {
			added = append(added, line)
		}
	}
	for _, line := range baseline {
		if !slices.Contains(current, line) {
			stale = append(stale, line)
		}
	}
	return added, stale
}

// readBaseline reads the baseline, or returns no loads when the file does not exist.
func readBaseline(baselinePath string) ([]string, error) {
	data, err := os.ReadFile(baselinePath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []string
	if err := json.Unmarshal(data, &lines); err != nil {
		return nil, fmt.Errorf("%s must be a JSON array of \"<client file> -> <server package>\" strings: %w", baselinePath, err)
	}
	return lines, nil
}

// writeBaseline writes the loads as an indented JSON array, with a trailing newline.
func writeBaseline(baselinePath string, lines []string) error {
	if lines == nil {
		lines = []string{}
	}
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(lines); err != nil {
		return err
	}
	return os.WriteFile(baselinePath, data.Bytes(), 0o644)
}
