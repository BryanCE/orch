package settings_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/runtime"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// parityWriteFile is the settings file path the script's in-memory manager carries.
const parityWriteFile types.SettingsFilePath = "/orch/settings.json"

// skillsUpdateCall is the recorded WriteSettingsSkills argument: the fields the TypeScript call sends.
type skillsUpdateCall struct {
	Install bool
	Store   orchd.Optional[string]
	Link    []string
}

// TestSettingsWriteParity runs the TypeScript writers and the Go writers over one settings text each
// and compares the settings the write leaves behind.
func TestSettingsWriteParity(t *testing.T) {
	writes := settingsWrites()
	for _, call := range parity.Calls(t, "scripts/parity/settings/write.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			base := parity.Arg[string](t, call, 0)
			reg := settings.TestRegistry(t)
			manager := settings.InMemorySettingsManager(reg, orchd.Some(base), parityWriteFile)
			write, known := writes[call.Fn]
			if !known {
				t.Fatalf("unknown parity function %q", call.Fn)
			}
			sameWritten(t, call, manager, write(t, call, reg, context.Background(), manager))
		})
	}
}

// sameWritten compares the write's error, else the JSON the manager now holds, else null.
func sameWritten(t *testing.T, call parity.Call, manager *settings.Manager, err error) {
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
}

// settingsWrites maps each TypeScript write the parity script calls to the Go write for one call.
func settingsWrites() map[string]func(*testing.T, parity.Call, *settings.Registry, context.Context, *settings.Manager) error {
	return map[string]func(*testing.T, parity.Call, *settings.Registry, context.Context, *settings.Manager) error{
		"WriteSettingsAllowedModels": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsAllowedModels(reg, ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
		},
		"WriteSettingsPreferredModels": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsPreferredModels(reg, ctx, manager, parity.Arg[map[types.AdapterId][]string](t, call, 1))
		},
		"WriteSettingsValue": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsValue(reg, ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[orchd.JsonValue](t, call, 2))
		},
		"ApplySettingsRepairs": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.ApplySettingsRepairs(reg, ctx, manager, parity.Arg[[]types.SettingsRepair](t, call, 1))
		},
		"ClearSettingsValue": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.ClearSettingsValue(reg, ctx, manager, parity.Arg[string](t, call, 1))
		},
		"WriteSettingsRuntime": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsRuntime(reg, ctx, manager, parity.Arg[runtime.OrchRuntime](t, call, 1))
		},
		"WriteSettingsDefault": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsDefault(reg, ctx, manager, parity.Arg[string](t, call, 1), parity.Arg[string](t, call, 2))
		},
		"WriteSettingsModels": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsModels(reg, ctx, manager, parity.Arg[map[types.AdapterId]string](t, call, 1))
		},
		"WriteSettingsThinking": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsThinking(reg, ctx, manager, parity.Arg[settings.ThinkingUpdate](t, call, 1))
		},
		"WriteSettingsSkills": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			recorded := parity.Arg[skillsUpdateCall](t, call, 1)
			update := settings.SkillsUpdate{Install: recorded.Install}
			settings.SetStore(&update, recorded.Store)
			settings.SetLink(&update, recorded.Link)
			return settings.WriteSettingsSkills(reg, ctx, manager, update)
		},
		"WriteSettingsEnabled": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsEnabled(reg, ctx, manager, parity.Arg[settings.SettingsEnabled](t, call, 1))
		},
		"WriteSettingsFullTree": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsFullTree(reg, ctx, manager)
		},
		"WriteSettingsNotify": func(t *testing.T, call parity.Call, reg *settings.Registry, ctx context.Context, manager *settings.Manager) error {
			return settings.WriteSettingsNotify(reg, ctx, manager, parity.Arg[[]types.NotifyEntry](t, call, 1))
		},
	}
}
