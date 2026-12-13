package setup

import (
	"errors"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestIOParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/setup/io.ts") {
		if call.Fn != "withSpinner" {
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		start := parity.Arg[string](t, call, 0)
		stop := parity.Arg[string](t, call, 1)
		if start != "start" || stop != "done" {
			t.Fatalf("unexpected spinner messages: %q, %q", start, stop)
		}
		if call.Result != nil && string(call.Result) == `"result"` {
			got, err := WithSpinner(start, stop, func() (string, error) { return "result", nil })
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		} else {
			_, err := WithSpinner(start, stop, func() (string, error) { return "", errors.New("failed") })
			if err == nil {
				t.Fatal("expected error")
			}
			parity.Same(t, call, err)
		}
	}
}
