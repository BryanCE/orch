package shell_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSettingsShellSaveParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/shell/save.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			reg, err := settings.LoadRegistry()
			if err != nil {
				t.Fatal(err)
			}
			picked := parity.Arg[json.RawMessage](t, call, 0)
			text := `{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}`
			file := types.SettingsFilePath("/orch/settings.json")
			manager := settings.SettingsManagerOver(reg, settings.InMemorySettingsStorage(orchd.Some(text), file))
			rows, err := shell.XLoadEntries(shell.SettingsLayers{Registry: reg, Global: manager})
			if err != nil {
				t.Fatal(err)
			}
			const key = "fleet.cross_space"
			var index int
			for i, row := range rows {
				if row.Spec.Key == key {
					index = i
					break
				}
			}
			focused := rows[index]
			state := settings.CreateEditorState(rows)
			layers := shell.SettingsLayers{Registry: reg, Global: manager, Save: func(ctx context.Context, write func() error) error { return write() }}
			session := &shell.Session{State: state, Layers: layers, Save: shell.GlobalSaveMode{}, Edit: shell.XEditFile(layers, shell.GlobalSaveMode{})}
			editing := types.EditingState{Mode: "editing", Settings: rows, FocusedIndex: int64(index), Focused: focused, Draft: types.BooleanValue(false), PendingWrites: []types.PendingWrite{}}
			value, err := types.DecodeSettingValue(focused.Spec.Type.Kind, picked)
			if err != nil {
				// A value of another kind than the row's reaches the reducer as the JSON it is.
				if value, err = types.DecodeSettingValue(types.SettingKindList, picked); err != nil {
					t.Fatal(err)
				}
			}
			if call.Fn == "CommitAndFlush" {
				err = shell.XCommitAndFlush(context.Background(), session, editing, value)
			} else {
				err = shell.XCommitPick(context.Background(), session, editing, value)
			}
			if err != nil {
				t.Fatal(err)
			}
			current, err := manager.Current()
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, map[string]any{"settings": current, "status": session.Status, "lines": []string{}})
		})
	}
}
