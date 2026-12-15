package settings

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// parityWriteFile is the settings file path the script's in-memory manager carries.
const parityWriteFile types.SettingsFilePath = "/orch/settings.json"

// TestSettingsWriteParity runs the TypeScript writers and the Go writers over one settings text each
// and compares the settings the write leaves behind.
func TestSettingsWriteParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/write.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			base := parity.Arg[string](t, call, 0)
			manager := InMemorySettingsManager(&base, parityWriteFile)
			ctx := context.Background()
			var err error
			switch call.Fn {
			case "WriteSettingsAllowedModels":
				err = WriteSettingsAllowedModels(ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
			case "WriteSettingsPreferredModels":
				err = WriteSettingsPreferredModels(ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
			case "WriteSettingsValue":
				err = WriteSettingsValue(ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[orchd.JsonValue](t, call, 2))
			case "ApplySettingsRepairs":
				err = ApplySettingsRepairs(ctx, manager, parity.Arg[[]types.SettingsRepair](t, call, 1))
			case "ClearSettingsValue":
				err = clearSettingsValue(ctx, manager, parity.Arg[string](t, call, 1))
			case "WriteSettingsRuntime":
				err = WriteSettingsRuntime(ctx, manager, parity.Arg[runtime.OrchRuntime](t, call, 1))
			case "WriteSettingsDefault":
				err = WriteSettingsDefault(ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2))
			case "WriteSettingsModels":
				err = WriteSettingsModels(ctx, manager, parity.Arg[map[types.AdapterId]string](t, call, 1))
			case "WriteSettingsThinking":
				err = writeSettingsThinking(ctx, manager, parity.Arg[thinkingUpdate](t, call, 1))
			case "WriteSettingsSkills":
				err = WriteSettingsSkills(ctx, manager, parity.Arg[SkillsUpdate](t, call, 1))
			case "WriteSettingsEnabled":
				err = WriteSettingsEnabled(ctx, manager, parity.Arg[SettingsEnabled](t, call, 1))
			case "WriteSettingsFullTree":
				err = WriteSettingsFullTree(ctx, manager)
			case "WriteSettingsNotify":
				err = WriteSettingsNotify(ctx, manager, parity.Arg[[]types.NotifyEntry](t, call, 1))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			if err != nil {
				parity.Same(t, call, err)
				return
			}
			text := manager.Text()
			if text == nil {
				parity.Same(t, call, json.RawMessage("null"))
				return
			}
			var root any
			if decodeErr := json.Unmarshal([]byte(*text), &root); decodeErr != nil {
				t.Fatalf("written text is not JSON: %v", decodeErr)
			}
			parity.Same(t, call, root)
		})
	}
}
