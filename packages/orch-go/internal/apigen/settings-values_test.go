package apigen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const settingsValuesSchemaFixture = `{
  "global": {
    "type": "object",
    "properties": {
      "schemaVersion": {"type": "number", "const": 1},
      "fleet": {"type": "object", "description": "Fleet limits.", "properties": {
        "max_depth": {"type": "integer", "description": "How deep a spawn tree may go."},
        "max_agents_total": {"type": "integer"},
        "min_free_memory_mb": {"type": "integer"}
      }},
      "timeouts": {"type": "object", "properties": {
        "wait_ms": {"type": "integer"},
        "acp_probe_ms": {"type": "integer"}
      }}
    }
  },
  "project": {
    "type": "object",
    "properties": {
      "schemaVersion": {"type": "number", "const": 1},
      "fleet": {"type": "object", "properties": {"max_depth": {"type": "integer"}}}
    }
  }
}`

const settingsValuesSpecFixture = `{
  "x-orch-settings-defaults": {
    "fleet": {"max_depth": 1, "min_free_memory_mb": 2048},
    "timeouts": {"wait_ms": 300000, "acp_probe_ms": 5000}
  }
}`

func TestSettingsValuesFillEveryDefault(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(spec, []byte(settingsValuesSpecFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := SettingsValues(writeSettingsSchema(t, settingsValuesSchemaFixture), spec)
	if err != nil {
		t.Fatal(err)
	}
	source := squeezed(string(files[settingsValuesFile]))
	for _, want := range []string{
		"package types",
		"type OrchSettings struct {",
		"Fleet OrchSettingsFleet `json:\"fleet\"`",
		"Timeouts OrchSettingsTimeouts `json:\"timeouts\"`",
		"type OrchSettingsFleet struct {",
		"MaxDepth int64 `json:\"max_depth\"`",
		"MinFreeMemoryMB int64 `json:\"min_free_memory_mb\"`",
		"MaxAgentsTotal *int64 `json:\"max_agents_total,omitempty\"`",
		"type OrchSettingsTimeouts struct {",
		"WaitMS int64 `json:\"wait_ms\"`",
		"ACPProbeMS int64 `json:\"acp_probe_ms\"`",
		"type GlobalSettings struct {",
		"Fleet GlobalSettingsFleet `json:\"fleet\"`",
		"type GlobalSettingsFleet struct {",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("the generated file lacks %q", want)
		}
	}
	if strings.Contains(source, "SchemaVersion") {
		t.Error("the schema version is not a setting")
	}
	global := source[strings.Index(source, "type GlobalSettingsFleet struct {"):]
	if strings.Contains(global, "MaxDepth") {
		t.Error("GlobalSettingsFleet holds a key the project file keeps")
	}
}

func TestSettingsValuesNameAWordTheRuleCapitalises(t *testing.T) {
	for key, want := range map[string]string{
		"request_timeout_ms": "RequestTimeoutMS",
		"ssh_command":        "SSHCommand",
		"receipt_ttl_ms":     "ReceiptTTLMS",
		"inherit_mcp":        "InheritMCP",
		"tcp_port":           "TCPPort",
		"connect_timeout_s":  "ConnectTimeoutS",
		"registry_url":       "RegistryURL",
	} {
		if got := valueName(key); got != want {
			t.Errorf("valueName(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestSettingsValuesRejectDefaultsThatAreMissing(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(spec, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SettingsValues(writeSettingsSchema(t, settingsValuesSchemaFixture), spec); err == nil {
		t.Fatal("a document without x-orch-settings-defaults was accepted")
	}
}
