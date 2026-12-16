package run_test

import (
	"bytes"
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"os"
	"strings"
	"testing"
)

// helperEnv marks the test binary run as the helper process TestHelperProcess is.
const helperEnv = "ORCH_RUN_HELPER_PROCESS"

// TestHelperProcess is not a test of its own: run as a helper process, it writes to standard error
// and returns. Outside a helper process it does nothing.
func TestHelperProcess(t *testing.T) {
	if os.Getenv(helperEnv) != "1" {
		return
	}
	_, _ = os.Stderr.WriteString("helper warning\n")
}

func TestExecSendsStandardErrorToTheCommandsWriter(t *testing.T) {
	var stderr bytes.Buffer
	_, err := run.Exec(context.Background(), run.Command{
		Name:   os.Args[0],
		Args:   []string{"-test.run=^TestHelperProcess$"},
		Env:    append(os.Environ(), helperEnv+"=1"),
		Stderr: &stderr,
	})
	if err != nil {
		t.Fatalf("Exec = %v", err)
	}
	if !strings.Contains(stderr.String(), "helper warning") {
		t.Fatalf("stderr = %q, want the helper's warning", stderr.String())
	}
}
