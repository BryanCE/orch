package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReadParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/read.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "declaredRuntime":
				parity.Same(t, call, settings.DeclaredRuntime(parity.Arg[types.OrchSettings](t, call, 0)))
			case "resolveWithSource":
				options := parity.Arg[settings.ResolveOptions](t, call, 0)
				parity.Same(t, call, settings.ResolveWithSource(options))
			case "resolveSetting":
				options := parity.Arg[settings.ResolveOptions](t, call, 0)
				parity.Same(t, call, settings.ResolveSetting(options))
			case "logLevelFor":
				parity.Same(t, call, logLevelAnswer(t, call))
			case "absentSettingsMessage":
				parity.Same(t, call, settings.AbsentSettingsMessage(parity.Arg[string](t, call, 0)))
			case "allowlistWithDefault":
				patterns := parity.Arg[[]string](t, call, 0)
				recorded := parity.Arg[string](t, call, 1)
				parity.Same(t, call, settings.AllowlistWithDefault(patterns, orchd.Some(recorded)))
			case "matchesModelPattern":
				parity.Same(t, call, settings.MatchesModelPattern(parity.Arg[[]string](t, call, 0), parity.Arg[string](t, call, 1)))
			case "allowedModelPatterns":
				cfg := parity.Arg[types.OrchSettings](t, call, 0)
				harness := parity.Arg[types.AdapterId](t, call, 1)
				parity.Same(t, call, settings.AllowedModelPatterns(cfg, harness))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}

// logLevelAnswer is LogLevelFor's answer for one call. An undefined environment value is left out of
// the recorded arguments, so a call with two arguments carries the value first.
func logLevelAnswer(t *testing.T, call parity.Call) types.LogLevel {
	env, settingsIndex := "", 0
	if len(call.Args) == 2 {
		env, settingsIndex = parity.Arg[string](t, call, 0), 1
	}
	cfg := parity.Arg[settings.LogSettings](t, call, settingsIndex)
	return settings.LogLevelFor(func(string) string { return env }, cfg)
}
