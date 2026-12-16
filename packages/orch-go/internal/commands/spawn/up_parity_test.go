package spawn_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type upParitySettings struct{ settings types.OrchSettings }

func (s upParitySettings) File() types.SettingsFilePath                { return "" }
func (s upParitySettings) Scope() types.SettingsScope                  { return types.GlobalSettingsScope{} }
func (s upParitySettings) Current() (types.OrchSettings, error)        { return s.settings, nil }
func (s upParitySettings) CurrentOrNull() (*types.OrchSettings, error) { return &s.settings, nil }
func (s upParitySettings) Effective() types.TunedSettings              { return types.TunedSettings{} }
func (s upParitySettings) Text() (orchd.Optional[string], error) {
	return orchd.Optional[string]{}, nil
}
func (s upParitySettings) Timeouts() (types.OrchSettingsTimeouts, error) {
	return types.OrchSettingsTimeouts{}, nil
}
func (s upParitySettings) Reload() (*types.OrchSettings, error) { return &s.settings, nil }
func (s upParitySettings) Update(context.Context, func(orchd.Optional[string]) (string, error)) error {
	return nil
}

func TestAgentCameUpParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/commands/spawn/up.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			key := parity.Arg[string](t, call, 0)
			answer := parity.Arg[struct {
				Startup orchd.StartupSignal `json:"startup"`
				Reached bool                `json:"reached"`
				State   *orchd.AgentState   `json:"state"`
			}](t, call, 1)
			var reached bool
			if err := json.Unmarshal(call.Result, &reached); err != nil {
				t.Fatal(err)
			}
			dir := clienttest.Dir(t)
			fake := clienttest.ServeAnswers(t, dir, func(method string) clienttest.Reply {
				if method != "agent-wait" {
					return clienttest.Reply{Refused: true}
				}
				state := "null"
				if answer.State != nil {
					state = `"` + string(*answer.State) + `"`
				}
				return clienttest.Reply{Result: `{"reached":` + strconv.FormatBool(answer.Reached) + `,"state":` + state + `}`}
			})
			var settings types.OrchSettings
			settings.Timeouts.SpawnAttachMS = 100
			settings.Links.ConnectTimeoutS = 1
			settings.Links.RequestTimeoutMS = 100
			got, err := spawn.AgentCameUp(t.Context(), types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: upParitySettings{settings}}, key, answer.Startup)
			if len(fake.Sent()) != 1 {
				t.Fatalf("requests = %d, want one", len(fake.Sent()))
			}
			parity.SameResult(t, call, got, err)
		})
	}
}
