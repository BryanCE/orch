package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fixtureModule is the module path the fixture tree is written under.
const fixtureModule = "example.com/fixture"

// fixture maps each Go file of the fixture module to the in-module packages it imports. The shared package
// internal/shared/util is reached by three client files and loads the store. The store imports client code.
var fixture = map[string][]string{
	"internal/commands/run.go":     {"internal/store"},
	"internal/commands/who.go":     {"internal/identity"},
	"internal/commands/list.go":    {"internal/shared/util"},
	"internal/cli/cli.go":          {"internal/helpers"},
	"internal/extensions/ext.go":   {"internal/shared/util"},
	"internal/helpers/helpers.go":  {"internal/shared/util"},
	"internal/shared/util/util.go": {"internal/store"},
	"internal/store/store.go":      {"internal/commands"},
	"internal/identity/self.go":    nil,
	"internal/identity/doc.go":     nil,
}

// Expected findings of the fixture when nothing is baselined, one per line of the output.
const (
	directLoad  = "check:layers FAIL internal/commands/run.go -> internal/store: client code loads server code"
	fileLoad    = "check:layers FAIL internal/commands/who.go -> internal/identity: client code loads server code"
	sharedLoad  = "check:layers FAIL internal/shared/util/util.go -> internal/store: client code loads server code, reached from internal/commands/list.go via internal/shared/util"
	reverseLoad = "check:layers FAIL internal/store/store.go -> internal/commands: server code loads the CLI"
)

// fixtureLoads is the baseline that matches every load of the fixture, in sorted order.
var fixtureLoads = []string{
	"internal/commands/run.go -> internal/store",
	"internal/commands/who.go -> internal/identity",
	"internal/shared/util/util.go -> internal/store",
	"internal/store/store.go -> internal/commands",
}

// fixtureFiles is the number of Go files in the fixture.
const fixtureFiles = 10

// writeFixture writes a module under root with one Go file per key of files, each importing the listed packages.
func writeFixture(t *testing.T, root string, files map[string][]string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+fixtureModule+"\n\ngo 1.26.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, imports := range files {
		var body strings.Builder
		body.WriteString("package p\n\nimport (\n")
		for _, imported := range imports {
			fmt.Fprintf(&body, "\t%q\n", fixtureModule+"/"+imported)
		}
		body.WriteString(")\n")
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// seedBaseline writes lines as the baseline file under root.
func seedBaseline(t *testing.T, root string, lines []string) {
	t.Helper()
	data, err := json.Marshal(lines)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "layers-baseline.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// readBaselineFile returns the lines of the baseline file under root.
func readBaselineFile(t *testing.T, root string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "layers-baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	if err := json.Unmarshal(data, &lines); err != nil {
		t.Fatal(err)
	}
	return lines
}

// run calls check on the fixture under root with the default baseline.
func run(root string, opts options) (int, string) {
	var out bytes.Buffer
	if opts.baseline == "" {
		opts.baseline = "layers-baseline.json"
	}
	code := check(root, opts, &out)
	return code, out.String()
}

// countLines counts the lines of out that start with prefix.
func countLines(out, prefix string) int {
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

func TestCheckReportsDirectLoads(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	code, out := run(root, options{})
	if code != 1 {
		t.Fatalf("exit code %d, want 1; output:\n%s", code, out)
	}
	for _, want := range []string{directLoad, fileLoad, sharedLoad, reverseLoad} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("output lacks %q; output:\n%s", want, out)
		}
	}
	if n := countLines(out, "check:layers FAIL "); n != 4 {
		t.Errorf("%d findings, want 4; output:\n%s", n, out)
	}
}

func TestBadImportReportedOnce(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	_, out := run(root, options{})
	if n := countLines(out, "check:layers FAIL internal/shared/util/util.go -> internal/store:"); n != 1 {
		t.Errorf("shared bad import reported %d times, want 1; output:\n%s", n, out)
	}
	if strings.Contains(out, "FAIL internal/cli/cli.go") || strings.Contains(out, "FAIL internal/extensions/ext.go") {
		t.Errorf("client files reported for a load they reach through shared code; output:\n%s", out)
	}
	if strings.Contains(out, "FAIL internal/helpers/") {
		t.Errorf("shared helper package reported as a load; output:\n%s", out)
	}
}

func TestSharedFileNamesItsClientFile(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	_, out := run(root, options{})
	if !strings.Contains(out, sharedLoad+"\n") {
		t.Errorf("output lacks %q; output:\n%s", sharedLoad, out)
	}
}

func TestServerFileLoadingClientFails(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	_, out := run(root, options{})
	if !strings.Contains(out, reverseLoad+"\n") {
		t.Errorf("output lacks %q; output:\n%s", reverseLoad, out)
	}
}

func TestBaselinedLoadsPass(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	seedBaseline(t, root, fixtureLoads)
	code, out := run(root, options{})
	if code != 0 {
		t.Fatalf("exit code %d, want 0; output:\n%s", code, out)
	}
	if want := fmt.Sprintf("check:layers ok: %d files, %d baseline loads left\n", fixtureFiles, len(fixtureLoads)); out != want {
		t.Errorf("output %q, want %q", out, want)
	}
}

func TestStaleBaselineLineFails(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	stale := "internal/commands/gone.go -> internal/store"
	seedBaseline(t, root, append(slices.Clone(fixtureLoads), stale))
	code, out := run(root, options{})
	if code != 1 {
		t.Fatalf("exit code %d, want 1; output:\n%s", code, out)
	}
	want := "check:layers FAIL " + stale + ": gone from the code; run go run ./tools/layers -prune\n"
	if !strings.Contains(out, want) {
		t.Errorf("output lacks %q; output:\n%s", want, out)
	}
	if got := readBaselineFile(t, root); !slices.Equal(got, append(slices.Clone(fixtureLoads), stale)) {
		t.Errorf("check without -prune rewrote the baseline: %q", got)
	}
}

func TestPruneRemovesStaleLines(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	staleClient := "internal/commands/gone.go -> internal/store"
	staleReverse := "internal/store/gone.go -> internal/commands"
	seedBaseline(t, root, append(slices.Clone(fixtureLoads), staleClient, staleReverse))
	code, out := run(root, options{prune: true})
	if code != 0 {
		t.Fatalf("exit code %d, want 0; output:\n%s", code, out)
	}
	if !strings.Contains(out, "check:layers pruned 2 loads gone from the code\n") {
		t.Errorf("output lacks the prune line; output:\n%s", out)
	}
	if got := readBaselineFile(t, root); !slices.Equal(got, fixtureLoads) {
		t.Errorf("baseline after prune %q, want %q", got, fixtureLoads)
	}
}

func TestPruneRemovesFixedReverseLoad(t *testing.T) {
	root := t.TempDir()
	clean := maps.Clone(fixture)
	clean["internal/store/store.go"] = nil
	writeFixture(t, root, clean)
	seedBaseline(t, root, fixtureLoads)
	code, out := run(root, options{prune: true})
	if code != 0 {
		t.Fatalf("exit code %d, want 0; output:\n%s", code, out)
	}
	if !strings.Contains(out, "check:layers pruned 1 loads gone from the code\n") {
		t.Errorf("output lacks the prune line; output:\n%s", out)
	}
	if got := readBaselineFile(t, root); !slices.Equal(got, fixtureLoads[:3]) {
		t.Errorf("baseline after prune %q, want %q", got, fixtureLoads[:3])
	}
}

func TestPruneNeverAddsLoads(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	seedBaseline(t, root, fixtureLoads[:1])
	code, out := run(root, options{prune: true})
	if code != 1 {
		t.Fatalf("exit code %d, want 1; output:\n%s", code, out)
	}
	if got := readBaselineFile(t, root); !slices.Equal(got, fixtureLoads[:1]) {
		t.Errorf("prune changed the baseline to %q, want %q", got, fixtureLoads[:1])
	}
}

func TestInitWritesBaselineOnce(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, fixture)
	code, out := run(root, options{initialize: true})
	if code != 0 {
		t.Fatalf("exit code %d, want 0; output:\n%s", code, out)
	}
	if got := readBaselineFile(t, root); !slices.Equal(got, fixtureLoads) {
		t.Errorf("init wrote %q, want %q", got, fixtureLoads)
	}
	code, out = run(root, options{initialize: true})
	if code != 1 || !strings.Contains(out, "already exists") {
		t.Errorf("second init exit %d, output:\n%s; want exit 1 saying the file exists", code, out)
	}
}
