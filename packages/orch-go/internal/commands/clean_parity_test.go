package commands

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type cleanParitySettings struct{ settings types.OrchSettings }

func (s cleanParitySettings) File() types.SettingsFilePath { return "" }
func (s cleanParitySettings) Scope() types.SettingsScope { return types.GlobalSettingsScope{} }
func (s cleanParitySettings) Current() (types.OrchSettings, error) { return s.settings, nil }
func (s cleanParitySettings) CurrentOrNull() (*types.OrchSettings, error) { return &s.settings, nil }
func (s cleanParitySettings) Effective() types.TunedSettings { return types.TunedSettings{} }
func (s cleanParitySettings) Text() *string { return nil }
func (s cleanParitySettings) Reload() (*types.OrchSettings, error) { return &s.settings, nil }
func (s cleanParitySettings) Update(context.Context, func(*string) string) error { return nil }

func TestCmdCleanParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/clean.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			malformed := parity.Arg[[]string](t, call, 0)
			dir := t.TempDir()
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				switch method {
				case "self":
					return clienttest.Reply{Result: `{"id":"operator","kind":"operator","depth":0,"space":null,"stored":null,"view":null}`}
				case "clean":
					return clienttest.Reply{Result: fmt.Sprintf(`{"malformed":%q,"closed":0,"reaped":[],"removed":[],"liveHolders":[],"worktrees":null}`, malformed)}
				default:
					return clienttest.Reply{Refused: true}
				}
			})
			var settings types.OrchSettings
			settings.Daemon.RequestTimeoutMS = 100
			services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: cleanParitySettings{settings}}
			previous := Stdout
			var output strings.Builder
			Stdout = &output
			err := CmdClean(t.Context(), services, nil)
			Stdout = previous
			if err != nil { t.Fatal(err) }
			if len(fake.Sent()) != 2 { t.Fatalf("requests = %d, want self and clean", len(fake.Sent())) }
			parity.Same(t, call, output.String())
		})
	}
}
