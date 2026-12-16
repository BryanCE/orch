package settings_test

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// A settings file that sets every tuned setting yields the same tuned settings as its JSON does.
func TestEffectiveMapsEveryTunedSetting(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	filled, err := json.Marshal(reg.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(filled, &file); err != nil {
		t.Fatal(err)
	}
	file["runtime"] = json.RawMessage(`"node"`)
	file["schemaVersion"] = json.RawMessage(strconv.Itoa(settings.SETTINGS_SCHEMA))
	stamped, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	text := string(stamped)
	manager := settings.InMemorySettingsManager(reg, orchd.Some(text), types.SettingsFilePath("/tmp/orch/settings.json"))
	if _, err := manager.Current(); err != nil {
		t.Fatal(err)
	}
	var want types.TunedSettings
	if err := json.Unmarshal(filled, &want); err != nil {
		t.Fatal(err)
	}
	if got := manager.Effective(); !reflect.DeepEqual(got, want) {
		t.Fatalf("tuned settings differ from the file's JSON:\n got %+v\nwant %+v", got, want)
	}
}
