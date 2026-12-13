package apigen

import (
	"strings"
	"testing"
)

func TestRoutesSourceKeepsTheTableOrder(t *testing.T) {
	source, err := routesSource([]byte(`{"x-orch-routes": [
		{"method": "watch", "verb": "post", "path": "/monitor", "tag": "daemon", "summary": "Watch.", "internal": false, "stream": true},
		{"method": "agent-status", "verb": "get", "path": "/agents/{target}", "tag": "agents", "summary": "Read \"one\".", "internal": true, "stream": false}
	]}`))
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

func TestRoutesSourceWithoutRoutesWritesAnEmptyTable(t *testing.T) {
	source, err := routesSource([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source), "type RPCMethod string", "var Routes = []Route{}")
}

func TestRoutesSourceRefusesTwoMethodsWithOneConstant(t *testing.T) {
	_, err := routesSource([]byte(`{"x-orch-routes": [{"method": "agent-status"}, {"method": "agentStatus"}]}`))
	if err == nil || !strings.Contains(err.Error(), "RPCMethodAgentStatus") {
		t.Errorf("want an error naming RPCMethodAgentStatus, got %v", err)
	}
}

func TestConstantsSourceWritesTheCLI(t *testing.T) {
	source, err := constantsSource([]byte(`{
		"x-orch-constants": {"orchHome": {"env": "ORCH_DIR"}},
		"x-orch-settings-defaults": {},
		"x-orch-cli": { "commands": [ {"name": "status"} ], "globalFlags": [] }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(source), `const CLIJSON = "{\"commands\":[{\"name\":\"status\"}],\"globalFlags\":[]}"`)
}

func TestRoutesSourceReadsTheFieldsOfAMethod(t *testing.T) {
	source, err := routesSource([]byte(`{
		"x-orch-routes": [{"method": "runs", "verb": "get", "path": "/runs", "tag": "reviews", "summary": "List."}, {"method": "spawn", "verb": "post", "path": "/agents", "tag": "agents", "summary": "Launch."}],
		"paths": {
			"/runs": {"get": {"operationId": "runs", "parameters": [
				{"name": "Orch-Caller", "in": "header", "schema": {"type": "string"}},
				{"name": "limit", "in": "query", "schema": {"type": "integer"}},
				{"name": "target", "in": "query", "schema": {"anyOf": [{"type": "string"}, {"type": "null"}]}},
				{"name": "states", "in": "query", "schema": {"type": "array", "items": {"$ref": "#/components/schemas/Flag"}}}
			]}},
			"/agents": {"post": {"operationId": "spawn", "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/SpawnBody"}}}}}}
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
