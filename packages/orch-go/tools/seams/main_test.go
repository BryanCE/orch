package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func plant(t *testing.T, root, dir, name, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, dir, name), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckReportsEachReachAroundTheSeam(t *testing.T) {
	root := t.TempDir()
	plant(t, root, "internal/commands/verbs", "show.go", `package verbs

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
`)
	plant(t, root, "internal/commands/verbs", "show_test.go", "package verbs\n\nimport \"fmt\"\n\nfunc init() { fmt.Println(\"a test may print\") }\n")
	plant(t, root, "internal/daemon/server", "env.go", `package server

import "os"

func home(getenv func(string) string) string { return getenv("HOME") + os.Getenv("USER") }
`)
	plant(t, root, "internal/backends", "env.go", "package backends\n\nimport \"os\"\n\nfunc env() []string { return os.Environ() }\n")
	plant(t, root, "internal/notify", "out.go", "package notify\n\nimport (\n\t\"os\"\n\n\t\"x/internal/output\"\n)\n\nvar Stdout = output.New(os.Stdout)\n")
	got, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"internal/backends/env.go:5 os.Environ goes around machine.Facts",
		"internal/commands/verbs/show.go:10 fmt.Println goes around the command's out",
		"internal/commands/verbs/show.go:11 fmt.Fprintf(os.Stdout, ...) goes around the command's out",
		"internal/commands/verbs/show.go:12 io.WriteString(os.Stdout, ...) goes around the command's out",
		"internal/commands/verbs/show.go:13 os.Stdout.WriteString goes around the command's out",
		"internal/daemon/server/env.go:5 os.Getenv goes around machine.Facts",
		"internal/notify/out.go:9 the package variable Stdout = output.New(...) goes around an out its caller passes",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("check =\n%q\nwant\n%q", got, want)
	}
}
