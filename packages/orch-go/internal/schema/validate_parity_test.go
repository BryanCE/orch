package schema_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
)

// TestValidateAcceptanceParity compares the Go validator's acceptance with each method's zod params schema.
func TestValidateAcceptanceParity(t *testing.T) {
	document, err := os.ReadFile(protocolDocument)
	if err != nil {
		t.Fatalf("read the protocol document: %v", err)
	}
	doc, err := schema.Load(document)
	if err != nil {
		t.Fatalf("load the protocol document: %v", err)
	}
	for _, call := range parity.Calls(t, "scripts/parity/schema/validate.ts") {
		method := parity.Arg[string](t, call, 0)
		value := call.Args[1]
		var raw json.RawMessage
		if err := json.Unmarshal(value, &raw); err != nil {
			t.Fatalf("decode %s value: %v", method, err)
		}
		_, err := doc.Params(method, raw)
		goOK := err == nil
		var expected struct {
			OK bool `json:"ok"`
		}
		if err := json.Unmarshal(call.Result, &expected); err != nil {
			t.Fatalf("decode %s result: %v", method, err)
		}
		if goOK != expected.OK {
			t.Errorf("DIFFERS: %s %s zod=%t go=%t", method, value, expected.OK, goOK)
		}
		if err != nil && err.Error() == fmt.Sprintf("schema: no method %q", method) {
			t.Errorf("DIFFERS: %s %s zod=%t go=%t", method, value, expected.OK, goOK)
		}
	}
}
