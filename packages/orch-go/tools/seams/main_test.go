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
	plant(t, root, "internal/agent", "facts.go", `package agent

import (
	"context"
	"os"
	"os/exec"
	"time"
)

func facts() (func(string) string, time.Time, *exec.Cmd, context.Context) {
	return os.Getenv, time.Now(), exec.Command("ps"), context.Background()
}
`)
	plant(t, root, "internal/agent", "order.go", "package agent\n\nimport \"context\"\n\nfunc first(ctx context.Context, name string) {}\n\nfunc second(name string, ctx context.Context) {}\n")
	plant(t, root, "cmd/orch", "main.go", "package main\n\nimport \"context\"\n\nfunc run(name string, ctx context.Context) {}\n")
	plant(t, root, "tools/gate", "gate.go", "package gate\n\nimport \"context\"\n\nfunc Run(ctx context.Context) {}\n")
	plant(t, root, "internal/machine", "machine.go", "package machine\n\nimport \"os\"\n\nvar getenv = os.Getenv\n")
	plant(t, root, "internal/notify", "out.go", "package notify\n\nimport (\n\t\"os\"\n\n\t\"x/internal/output\"\n)\n\nvar Stdout = output.New(os.Stdout)\n")
	got, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"cmd/orch/main.go:5 the context parameter of run after another parameter goes around Go's ctx-first order",
		"internal/agent/facts.go:11 context.Background goes around the caller's ctx",
		"internal/agent/facts.go:11 exec.Command goes around the runner its root passes",
		"internal/agent/facts.go:11 os.Getenv goes around machine.Facts",
		"internal/agent/facts.go:11 time.Now goes around machine.Facts",
		"internal/agent/order.go:7 the context parameter of second after another parameter goes around Go's ctx-first order",
		"internal/backends/env.go:5 os.Environ goes around machine.Facts",
		"internal/commands/verbs/show.go:10 fmt.Println goes around the out its caller passes",
		"internal/commands/verbs/show.go:11 fmt.Fprintf(os.Stdout, ...) goes around the out its caller passes",
		"internal/commands/verbs/show.go:12 io.WriteString(os.Stdout, ...) goes around the out its caller passes",
		"internal/commands/verbs/show.go:13 os.Stdout.WriteString goes around the out its caller passes",
		"internal/daemon/server/env.go:5 os.Getenv goes around machine.Facts",
		"internal/notify/out.go:9 the package variable Stdout = output.New(...) goes around an out its caller passes",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("check =\n%q\nwant\n%q", got, want)
	}
}
