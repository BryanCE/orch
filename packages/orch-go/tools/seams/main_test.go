package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCheckReportsEachWriteAroundTheSeam(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, commandsDir, "verbs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := `package verbs

import (
	"fmt"
	"io"
	"os"
)

func show(out io.Writer) {
	fmt.Println("bare")
	fmt.Fprintf(os.Stdout, "named %d\n", 1)
	io.WriteString(os.Stdout, "written")
	os.Stdout.WriteString("direct")
	fmt.Fprintln(out, "through the seam")
	child := struct{ Stdout io.Writer }{}
	child.Stdout = os.Stdout
}
`
	if err := os.WriteFile(filepath.Join(dir, "show.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "show_test.go"), []byte("package verbs\n\nimport \"fmt\"\n\nfunc init() { fmt.Println(\"a test may print\") }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"internal/commands/verbs/show.go:10 fmt.Println writes around commands.Stdout. Write it to commands.Stdout",
		"internal/commands/verbs/show.go:11 fmt.Fprintf(os.Stdout, ...) writes around commands.Stdout. Write it to commands.Stdout",
		"internal/commands/verbs/show.go:12 io.WriteString(os.Stdout, ...) writes around commands.Stdout. Write it to commands.Stdout",
		"internal/commands/verbs/show.go:13 os.Stdout.WriteString writes around commands.Stdout. Write it to commands.Stdout",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("check = %q, want %q", got, want)
	}
}
