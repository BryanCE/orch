package apigen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const methodTypesFixture = `{
  "components": {"schemas": {
    "Caller": {"type": "object"},
    "OrchPairRequest": {"type": "object"},
    "Ok": {"type": "object"},
    "Role": {"type": "string", "enum": ["orch", "worker"]},
    "ProcessLiveResult": {"type": "object"},
    "RenameResult": {"type": "object"}
  }},
  "x-orch-methods": {
    "daemon-status": {"params": {"type": "null"}, "result": {"$ref": "#/$defs/Ok"}},
    "orch-pair": {"params": {"$ref": "#/components/schemas/OrchPairRequest"}, "result": {"$ref": "#/components/schemas/Ok"}},
    "process-live": {
      "params": {"type": "object", "properties": {"target": {"type": "string", "description": "The agent."}}, "required": ["target"]},
      "result": {"type": "object", "properties": {"live": {"type": "boolean"}}, "required": ["live"]}
    },
    "rename": {
      "params": {"type": "object", "properties": {
        "caller": {"$ref": "#/$defs/Caller"},
        "role": {"$ref": "#/$defs/Role"},
        "names": {"type": "array", "prefixItems": [{"type": "string"}, {"type": "string"}]},
        "limit": {"anyOf": [{"type": "integer"}, {"type": "null"}]},
        "place": {"type": "object", "properties": {"tab": {"type": "string"}}}
      }, "required": ["caller", "names", "limit"]},
      "result": {"type": "object", "properties": {"name": {"type": "string"}}}
    },
    "settings-reload": {"params": {"type": "null"}, "result": {"type": "null"}}
  }
}`

func methodTypes(t *testing.T, document string) (string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := WireFiles(path)
	return squeezed(string(files["methods.gen.go"])), err
}

func TestWireFilesDeclareEachMethodsTypes(t *testing.T) {
	source, err := methodTypes(t, methodTypesFixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"package wire",
		"type DaemonStatusResult = orchd.Ok",
		"type OrchPairParams = orchd.OrchPairRequest",
		"type OrchPairResult = orchd.Ok",
		"type ProcessLiveParams struct {",
		"// The agent.",
		"Target string `json:\"target\"`",
		"type ProcessLiveResult = orchd.ProcessLiveResult",
		"type RenameParams struct {",
		"Caller orchd.Caller `json:\"caller\"`",
		"Role *orchd.Role `json:\"role,omitempty\"`",
		"Names []string `json:\"names\"`",
		"Limit *int64 `json:\"limit\"`",
		"Place *RenameParamsPlace `json:\"place,omitempty\"`",
		"type RenameParamsPlace struct {",
		"Tab *string `json:\"tab,omitempty\"`",
		"type RenameResult = orchd.RenameResult",
		"type Handlers struct {",
		"DaemonStatus func(ctx context.Context, emit types.RpcEventEmitter, request types.RpcRequestContext) (DaemonStatusResult, error)",
		"ProcessLive func(ctx context.Context, params ProcessLiveParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (ProcessLiveResult, error)",
		"SettingsReload func(ctx context.Context, emit types.RpcEventEmitter, request types.RpcRequestContext) error",
		"func (h Handlers) Table() types.RpcHandlers {",
		"table[\"process-live\"] = func(ctx context.Context, raw json.RawMessage, emit types.RpcEventEmitter, request types.RpcRequestContext) (json.RawMessage, error) {",
		"var params ProcessLiveParams",
		"return encodeReply(h.ProcessLive(ctx, params, emit, request))",
		"table[\"daemon-status\"] = func(ctx context.Context, _ json.RawMessage, emit types.RpcEventEmitter, request types.RpcRequestContext) (json.RawMessage, error) {",
		"return encodeReply(h.DaemonStatus(ctx, emit, request))",
		"return noReply(h.SettingsReload(ctx, emit, request))",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("the generated file lacks %q", want)
		}
	}
	for _, absent := range []string{"DaemonStatusParams", "SettingsReloadParams", "SettingsReloadResult"} {
		if strings.Contains(source, absent) {
			t.Errorf("the generated file holds %q", absent)
		}
	}
}

func TestWireFilesDeclareAResultTheDocumentDoesNotName(t *testing.T) {
	source, err := methodTypes(t, `{"components": {"schemas": {}}, "x-orch-methods": {"host-key": {"params": {"type": "null"}, "result": {"type": "object", "properties": {"key": {"type": "string"}}, "required": ["key"]}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(source, "type HostKeyResult struct") || strings.Contains(source, "orchd.") {
		t.Fatalf("the result is not declared in package wire:\n%s", source)
	}
}

func TestWireFilesWritesAnOptionalNullableParamAsAPatch(t *testing.T) {
	source, err := methodTypes(t, `{"components": {"schemas": {}}, "x-orch-methods": {"claim-identity": {"params": {"type": "object", "properties": {"space": {"type": ["string", "null"]}, "label": {"type": ["string", "null"]}}, "required": ["label"]}, "result": {"type": "null"}}}}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Space orchd.Patch[string] `json:\"space,omitzero\"`",
		"Label *string `json:\"label\"`",
		"\"github.com/BryanCE/orch/packages/orch-go/internal/orchd\"",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("the generated file lacks %q:\n%s", want, source)
		}
	}
}

func TestWireFilesRejectADocumentWithoutMethods(t *testing.T) {
	if _, err := methodTypes(t, `{"components": {"schemas": {}}}`); err == nil || !strings.Contains(err.Error(), "no x-orch-methods") {
		t.Fatalf("error: %v", err)
	}
}
