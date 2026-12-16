package apigen_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

func TestSchemasKeepTheDocumentsKeyOrder(t *testing.T) {
	document := `{"openapi":"3.1.0","components":{"schemas":{"B":{"type":"object","properties":{"z":{"type":"string"},"a":{"type":"number"}}},"A":{"type":"string"}}},
		"x-orch-methods":{"ping":{"params":{"type":"null"},"result":{"$ref":"#/components/schemas/B"}}},
		"x-orch-checks":[{"name":"non-blank","message":"must not be blank"}]}`
	got, err := apigen.SchemasJSON([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"components":{"schemas":{"B":{"type":"object","properties":{"z":{"type":"string"},"a":{"type":"number"}}},"A":{"type":"string"}}},"x-orch-methods":{"ping":{"params":{"type":"null"},"result":{"$ref":"#/components/schemas/B"}}},"x-orch-checks":[{"name":"non-blank","message":"must not be blank"}]}` + "\n"
	if string(got) != want {
		t.Fatalf("schemas:\n got %s\nwant %s", got, want)
	}
}

func TestSchemasOfADocumentWithoutTheSectionsAreEmpty(t *testing.T) {
	got, err := apigen.SchemasJSON([]byte(`{"openapi":"3.1.0"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"components":{"schemas":{}},"x-orch-methods":{},"x-orch-checks":[]}` + "\n"
	if string(got) != want {
		t.Fatalf("schemas:\n got %s\nwant %s", got, want)
	}
}
