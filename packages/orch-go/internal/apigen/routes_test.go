package apigen_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/apigen"
)

func TestRoutesSourceKeepsTheDocumentOrder(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{"paths": {
		"/monitor": {"post": {"operationId": "watch", "tags": ["daemon"], "summary": "Watch.", "responses": {"200": {"content": {"application/x-ndjson": {}}}}}},
		"/agents/{target}": {"get": {"operationId": "agent-status", "tags": ["agents"], "summary": "Read \"one\".", "x-internal": true, "responses": {"200": {"content": {"application/json": {}}}}}}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	watch := `{Method: "watch", Verb: "post", Path: "/monitor", Tag: "daemon", Summary: "Watch.", Internal: false, Stream: true, Fields: []RouteField{}},`
	status := `{Method: "agent-status", Verb: "get", Path: "/agents/{target}", Tag: "agents", Summary: "Read \"one\".", Internal: true, Stream: false, Fields: []RouteField{}},`
	assertContains(t, text, "type RPCMethod string", `RPCMethodWatch`, `RPCMethodAgentStatus RPCMethod = "agent-status"`, "type Route struct {", watch, status)
	if strings.Index(text, watch) > strings.Index(text, status) {
		t.Errorf("the routes must keep the order of the document:\n%s", text)
	}
}

func TestRoutesSourceReadsVerbsInOrderAndSkipsOtherKeys(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{"paths": {
		"/x": {
			"summary": "Shared by both verbs.",
			"parameters": [],
			"delete": {"operationId": "remove", "tags": ["t"], "summary": "Remove."},
			"get": {"operationId": "read", "tags": ["t"], "summary": "Read."}
		}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	remove := `{Method: "remove", Verb: "delete", Path: "/x", Tag: "t", Summary: "Remove.", Internal: false, Stream: false, Fields: []RouteField{}},`
	read := `{Method: "read", Verb: "get", Path: "/x", Tag: "t", Summary: "Read.", Internal: false, Stream: false, Fields: []RouteField{}},`
	assertContains(t, text, remove, read)
	if strings.Index(text, remove) > strings.Index(text, read) {
		t.Errorf("the verbs of a path must keep the order of the document:\n%s", text)
	}
}

func TestRoutesSourceReadsInternalAndStreamFromTheOperation(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{"paths": {
		"/c": {"get": {"operationId": "plain", "tags": ["t"], "summary": "Plain.", "responses": {"200": {"content": {"application/json": {}}}}}},
		"/s": {"post": {"operationId": "stream-it", "tags": ["t"], "summary": "Stream.", "responses": {"200": {"content": {"application/x-ndjson": {}}}}}},
		"/e": {"get": {"operationId": "error-stream", "tags": ["t"], "summary": "Error only.", "responses": {"400": {"content": {"application/x-ndjson": {}}}}}}
	}}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source),
		`{Method: "plain", Verb: "get", Path: "/c", Tag: "t", Summary: "Plain.", Internal: false, Stream: false, Fields: []RouteField{}},`,
		`{Method: "stream-it", Verb: "post", Path: "/s", Tag: "t", Summary: "Stream.", Internal: false, Stream: true, Fields: []RouteField{}},`,
		`{Method: "error-stream", Verb: "get", Path: "/e", Tag: "t", Summary: "Error only.", Internal: false, Stream: false, Fields: []RouteField{}},`,
	)
}

func TestRoutesSourceWithoutOperationsWritesAnEmptyTable(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source), "type RPCMethod string", "var Routes = []Route{}")
}

func TestRoutesSourceIgnoresXOrchRoutes(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{"x-orch-routes": [
		{"method": "watch", "verb": "post", "path": "/monitor", "tag": "daemon", "summary": "Watch.", "internal": false, "stream": true}
	]}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source), "var Routes = []Route{}")
	if strings.Contains(string(source), "RPCMethodWatch") {
		t.Errorf("x-orch-routes must not declare a method:\n%s", source)
	}
}

func TestRoutesSourceRefusesAnOperationWithoutItsFacts(t *testing.T) {
	cases := map[string]struct {
		operation string
		want      string
	}{
		"no operationId": {`{"tags": ["t"], "summary": "S."}`, "get /x has no operationId"},
		"no tags":        {`{"operationId": "read", "summary": "S."}`, "get /x has no tags"},
		"no summary":     {`{"operationId": "read", "tags": ["t"]}`, "get /x has no summary"},
	}
	for name, c := range cases {
		_, err := apigen.RoutesSource([]byte(`{"paths": {"/x": {"get": ` + c.operation + `}}}`))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error containing %q, got %v", name, c.want, err)
		}
	}
}

func TestRoutesSourceRefusesTwoMethodsWithOneConstant(t *testing.T) {
	_, err := apigen.RoutesSource([]byte(`{"paths": {
		"/a": {"get": {"operationId": "agent-status", "tags": ["t"], "summary": "S."}},
		"/b": {"get": {"operationId": "agentStatus", "tags": ["t"], "summary": "S."}}
	}}`))
	if err == nil || !strings.Contains(err.Error(), "RPCMethodAgentStatus") {
		t.Errorf("want an error naming RPCMethodAgentStatus, got %v", err)
	}
}

func TestConstantsSourceWritesTheCLI(t *testing.T) {
	source, err := apigen.ConstantsSource([]byte(`{
		"x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
		"x-orch-errors": {"statusByCode": {}, "methodsByCode": {}},
		"x-orch-settings-defaults": {},
		"x-orch-cli": { "commands": [ {"name": "status"} ], "globalFlags": [], "exitCodes": [{"name":"success","code":0,"meaning":"ok"}] }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source), `const CLIJSON = "{\"commands\":[{\"name\":\"status\"}],\"globalFlags\":[],\"exitCodes\":[{\"name\":\"success\",\"code\":0,\"meaning\":\"ok\"}]}"`)
}

func TestRoutesSourceReadsTheFieldsOfAMethod(t *testing.T) {
	source, err := apigen.RoutesSource([]byte(`{
		"paths": {
			"/runs": {"get": {"operationId": "runs", "tags": ["reviews"], "summary": "List.", "parameters": [
				{"name": "Orch-Caller", "in": "header", "schema": {"type": "string"}},
				{"name": "limit", "in": "query", "schema": {"type": "integer"}},
				{"name": "target", "in": "query", "schema": {"anyOf": [{"type": "string"}, {"type": "null"}]}},
				{"name": "states", "in": "query", "schema": {"type": "array", "items": {"$ref": "#/components/schemas/Flag"}}}
			]}},
			"/agents": {"post": {"operationId": "spawn", "tags": ["agents"], "summary": "Launch.", "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/SpawnBody"}}}}}}
		},
		"components": {"schemas": {
			"Flag": {"type": "boolean"},
			"SpawnBody": {"type": "object", "properties": {"names": {"type": "array", "items": {"type": "string"}}, "depth": {"type": ["number", "null"]}}}
		}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source),
		`Fields: []RouteField{{Name: "limit", Kind: "number", Array: false}, {Name: "states", Kind: "boolean", Array: true}, {Name: "target", Kind: "text", Array: false}}},`,
		`Fields: []RouteField{{Name: "depth", Kind: "number", Array: false}, {Name: "names", Kind: "text", Array: true}}},`,
	)
}

// assertContains fails the test for each wanted text that source lacks.
func assertContains(t *testing.T, source string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(source, want) {
			t.Errorf("source lacks %q:\n%s", want, source)
		}
	}
}
