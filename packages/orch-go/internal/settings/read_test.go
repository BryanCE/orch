package settings

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReadParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/settings/read.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			switch call.Fn {
			case "declaredRuntime":
				parity.Same(t, call, DeclaredRuntime(parity.Arg[types.OrchSettings](t, call, 0)))
			case "resolveWithSource":
				options := parity.Arg[ResolveOptions](t, call, 0)
				parity.Same(t, call, ResolveWithSource(options))
			case "resolveSetting":
				options := parity.Arg[ResolveOptions](t, call, 0)
				parity.Same(t, call, ResolveSetting(options))
			case "logLevelFor":
				// An undefined environment value is left out of the recorded arguments.
				var env *string
				settingsIndex := 0
				if len(call.Args) == 2 {
					value := parity.Arg[string](t, call, 0)
					env = &value
					settingsIndex = 1
				}
				settings := parity.Arg[LogSettings](t, call, settingsIndex)
				getenv := func(string) string {
					if env == nil {
						return ""
					}
					return *env
				}
				parity.Same(t, call, LogLevelFor(getenv, settings))
			case "absentSettingsMessage":
				parity.Same(t, call, AbsentSettingsMessage(parity.Arg[string](t, call, 0)))
			case "allowlistWithDefault":
				patterns := parity.Arg[[]string](t, call, 0)
				recorded := parity.Arg[string](t, call, 1)
				parity.Same(t, call, AllowlistWithDefault(patterns, orchd.Some(recorded)))
			case "matchesModelPattern":
				parity.Same(t, call, MatchesModelPattern(parity.Arg[[]string](t, call, 0), parity.Arg[string](t, call, 1)))
			case "allowedModelPatterns":
				settings := parity.Arg[types.OrchSettings](t, call, 0)
				harness := parity.Arg[types.AdapterId](t, call, 1)
				parity.Same(t, call, AllowedModelPatterns(settings, harness))
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
