//go:build linux

package pty

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNodePtyProviderParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/pty/node-pty.ts") {
		if call.Fn != "nodePtyProvider" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, NodePtyProvider())
	}
}

func TestNativePtyStartsAndReadsShell(t *testing.T) {
	provider := NodePtyProvider()
	process, err := provider.Spawn(t.Context(), types.PtySpawnRequest{File: "/bin/sh", Args: []string{}, Cwd: t.TempDir(), Env: map[string]*string{}, Term: "xterm", Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	exited := make(chan types.PtyExit, 1)
	process.OnData(func(data string) { output.WriteString(data) })
	process.OnExit(func(exit types.PtyExit) { exited <- exit })
	process.Write("printf 'pty-ok\\n'\nexit\n")
	<-exited
	if !strings.Contains(output.String(), "pty-ok") {
		t.Fatalf("pty output = %q", output.String())
	}
}
