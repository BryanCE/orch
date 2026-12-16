package verbs_test

import (
	"bytes"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"testing"

	outputpkg "github.com/BryanCE/orch/packages/orch-go/internal/output"
)

func captureOut(t *testing.T) (*bytes.Buffer, *outputpkg.Output) {
	t.Helper()
	var buffer bytes.Buffer
	return &buffer, outputpkg.New(&buffer)
}

func TestEmit(t *testing.T) {
	out, writer := captureOut(t)
	verbs.Emit(writer, map[string]string{"a": "b"}, "text", false)
	verbs.Emit(writer, map[string]string{"a": "b"}, "text", true)
	if out.String() != "text\n{\"a\":\"b\"}\n" {
		t.Fatalf("got %q", out.String())
	}
}
