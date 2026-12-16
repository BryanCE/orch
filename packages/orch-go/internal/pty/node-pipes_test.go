package pty_test

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestNodePipesParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/pty/node-pipes.ts") {
		if call.Fn != "nodePipes" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		request := parity.Arg[types.PipesSpawn](t, call, 0)
		_, err := pty.NodePipes(request, logtest.NewRecorder())
		parity.SameError(t, call, err)
	}
}

func TestNodePipesProcess(t *testing.T) {
	if os.Getenv("ORCH_NODE_PIPES_HELPER") == "1" {
		if _, err := os.Stdout.WriteString("pipe-ok"); err != nil {
			t.Fatal(err)
		}
		return
	}
	process, err := pty.NodePipes(types.PipesSpawn{Argv: []string{os.Args[0], "-test.run=^TestNodePipesProcess$"}, Cwd: t.TempDir(), Env: map[string]string{"ORCH_NODE_PIPES_HELPER": "1"}}, logtest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(process.Output)
	if err != nil {
		t.Fatal(err)
	}
	<-process.Exited
	if !strings.HasPrefix(string(output), "pipe-ok") {
		t.Fatalf("output = %q", output)
	}
}
