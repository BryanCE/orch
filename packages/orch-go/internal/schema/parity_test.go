package schema_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// protocolDocument is the protocol document the TypeScript side writes, relative to this package.
const protocolDocument = "../../../orch/protocol/openapi.json"

// recordedOutcome is what the TypeScript parse returned: a request with its params when it was
// accepted, or an error line with its code and message when it was rejected.
type recordedOutcome struct {
	Kind   *string         `json:"kind"`
	Error  *recordedError  `json:"error"`
	Params json.RawMessage `json:"params"`
}

type recordedError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// TestRequestParamsParity checks Params against every request the TypeScript parse recorded.
func TestRequestParamsParity(t *testing.T) {
	document, err := os.ReadFile(protocolDocument)
	if err != nil {
		t.Fatalf("read the protocol document: %v", err)
	}
	doc, err := schema.Load(document)
	if err != nil {
		t.Fatalf("load the protocol document: %v", err)
	}
	calls := parity.Calls(t, "scripts/parity/protocol/validate.ts")
	first := parity.Arg[string](t, calls[0], 0)
	if _, err := doc.Params(first, nil); err != nil && err.Error() == fmt.Sprintf("schema: no method %q", first) {
		t.Skip("the protocol document has no x-orch-methods yet")
	}
	for _, call := range calls {
		checkRequestParams(t, doc, call)
	}
}

// checkRequestParams compares one recorded parse with Params. A rejected request must fail with the
// recorded message, and an accepted one must return the recorded params.
func checkRequestParams(t *testing.T, doc *schema.Document, call parity.Call) {
	t.Helper()
	method := parity.Arg[string](t, call, 0)
	var raw []byte
	if len(call.Args) > 1 {
		raw = call.Args[1]
	}
	var recorded recordedOutcome
	if err := json.Unmarshal(call.Result, &recorded); err != nil {
		t.Errorf("%s: read the recorded result: %v", argsJSON(t, call), err)
		return
	}
	out, err := doc.Params(method, raw)
	switch {
	case recorded.Kind == nil:
		if err != nil {
			t.Errorf("%s: Params failed on a request the TypeScript side accepts: %v", argsJSON(t, call), err)
			return
		}
		want := recorded.Params
		if want == nil {
			want = json.RawMessage("null")
		}
		parity.Same(t, parity.Call{Fn: call.Fn, Args: call.Args, Result: want}, json.RawMessage(out))
	case *recorded.Kind == "error" && recorded.Error != nil && recorded.Error.Code == "INVALID_PARAMS":
		if err == nil {
			t.Errorf("%s: Params accepted a request the TypeScript side rejects with %q", argsJSON(t, call), recorded.Error.Message)
			return
		}
		if err.Error() != recorded.Error.Message {
			t.Errorf("%s: error text\n got: %q\nwant: %q", argsJSON(t, call), err.Error(), recorded.Error.Message)
		}
	default:
		t.Errorf("%s: unexpected recorded result %s", argsJSON(t, call), call.Result)
	}
}

// argsJSON names a recorded call by its method and args, as JSON.
func argsJSON(t *testing.T, call parity.Call) string {
	t.Helper()
	args, err := json.Marshal(call.Args)
	if err != nil {
		t.Fatalf("encode the args of %s: %v", call.Fn, err)
	}
	return fmt.Sprintf("%s %s", call.Fn, args)
}
