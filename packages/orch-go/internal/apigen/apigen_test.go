package apigen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// apiFromDocument is apiSource run on a document written to a temporary file.
func apiFromDocument(t *testing.T, document string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	code, err := apiSource(path, passSet{sealedUnions: true, optionalStrings: true, optionalContainers: true, optionalValues: schemaNames{"Row": true}, nullValues: schemaNames{"Row": true}, namedIds: true})
	if err != nil {
		t.Fatal(err)
	}
	return string(code)
}

// squash is code with every run of white space as one space, so a test does not depend on gofmt's alignment.
func squash(code string) string { return strings.Join(strings.Fields(code), " ") }

const pingDocument = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{"/ping":{"get":{"operationId":"ping","responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Pong"}}}}}}}},
"components":{"schemas":{"Pong":{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}},"ReplyLine":{"type":"object","properties":{"result":{}}}}}}`

func TestModelsConfigurationWritesModelsOnly(t *testing.T) {
	generate := modelsConfiguration(passSet{sealedUnions: true, optionalStrings: true, optionalContainers: true, optionalValues: schemaNames{"Row": true}, nullValues: schemaNames{"Row": true}, namedIds: true}).Generate
	if !generate.Models || generate.Client || generate.EchoServer || generate.ChiServer || generate.GinServer || generate.StdHTTPServer || generate.Strict || generate.EmbeddedSpec {
		t.Errorf("generate options: %+v", generate)
	}
}

func TestAPISourceHasNoClient(t *testing.T) {
	code := apiFromDocument(t, pingDocument)
	if !strings.Contains(code, "type Pong struct") {
		t.Errorf("no Pong model:\n%s", code)
	}
	for _, client := range []string{"type Client struct", "ClientWithResponses", "PingResponse"} {
		if strings.Contains(code, client) {
			t.Errorf("the output holds %q", client)
		}
	}
}
