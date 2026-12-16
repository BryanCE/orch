package adapters_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaudeSettingsWritersUseTemporaryFiles(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "nested", "settings.json")
	value, err := schema.Decode([]byte(`{"model":"sonnet"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := adapters.XwriteWorkerSettings(file, value); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{\n  \"model\": \"sonnet\"\n}\n" {
		t.Fatalf("settings text: %s", data)
	}
	if err := adapters.XpublishSnapshot(file, "different"); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{\n  \"model\": \"sonnet\"\n}\n" {
		t.Fatalf("snapshot replaced existing file: %s", data)
	}
	entries, err := os.ReadDir(filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "settings.json" {
		t.Fatalf("temporary file remains: %#v", entries)
	}
}

func TestClaudeWorkerSettingsFileIsContentAddressed(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "settings.json")
	current, err := schema.Decode([]byte(`{"env":{"KEEP":"yes"}}`))
	if err != nil {
		t.Fatal(err)
	}
	path, err := adapters.WorkerSettingsFile(install, current, types.WorkerPolicy{InheritMcp: false}, types.OrchSettings{})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != adapters.XsettingsText(adapters.XwithConnectorSwitch(current, types.WorkerPolicy{InheritMcp: false})) {
		t.Fatalf("worker settings: %s", data)
	}
}
