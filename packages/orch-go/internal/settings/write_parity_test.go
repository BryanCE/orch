package settings

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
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
			reg := testRegistry(t)
			manager := InMemorySettingsManager(reg, orchd.Some(base), parityWriteFile)
			ctx := context.Background()
			var err error
			switch call.Fn {
			case "WriteSettingsAllowedModels":
				err = WriteSettingsAllowedModels(reg, ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
			case "WriteSettingsPreferredModels":
				err = WriteSettingsPreferredModels(reg, ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
			case "WriteSettingsValue":
				err = WriteSettingsValue(reg, ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[orchd.JsonValue](t, call, 2))
			case "ApplySettingsRepairs":
				err = ApplySettingsRepairs(reg, ctx, manager, parity.Arg[[]types.SettingsRepair](t, call, 1))
			case "ClearSettingsValue":
				err = clearSettingsValue(reg, ctx, manager, parity.Arg[string](t, call, 1))
			case "WriteSettingsRuntime":
				err = WriteSettingsRuntime(reg, ctx, manager, parity.Arg[runtime.OrchRuntime](t, call, 1))
			case "WriteSettingsDefault":
				err = WriteSettingsDefault(reg, ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2))
			case "WriteSettingsModels":
				err = WriteSettingsModels(reg, ctx, manager, parity.Arg[map[types.AdapterId]string](t, call, 1))
			case "WriteSettingsThinking":
				err = writeSettingsThinking(reg, ctx, manager, parity.Arg[thinkingUpdate](t, call, 1))
			case "WriteSettingsSkills":
				err = WriteSettingsSkills(reg, ctx, manager, parity.Arg[SkillsUpdate](t, call, 1))
			case "WriteSettingsEnabled":
				err = WriteSettingsEnabled(reg, ctx, manager, parity.Arg[SettingsEnabled](t, call, 1))
			case "WriteSettingsFullTree":
				err = WriteSettingsFullTree(reg, ctx, manager)
			case "WriteSettingsNotify":
				err = WriteSettingsNotify(reg, ctx, manager, parity.Arg[[]types.NotifyEntry](t, call, 1))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			if err != nil {
				parity.SameError(t, call, err)
				return
			}
			text, err := manager.Text()
			if err != nil {
				parity.SameError(t, call, err)
				return
			}
			if !text.Set {
				parity.Same(t, call, json.RawMessage("null"))
				return
			}
			var root any
			if decodeErr := json.Unmarshal([]byte(text.Value), &root); decodeErr != nil {
				t.Fatalf("written text is not JSON: %v", decodeErr)
			}
			parity.Same(t, call, root)
		})
	}
}
