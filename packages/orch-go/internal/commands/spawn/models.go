package spawn

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"os"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// admittedModel is a model orchd admitted on a harness, and whether that harness's running sessions take a new one.
type admittedModel = wire.AdmitModelResult

// AdmitModel asks orchd to admit model on harness: its policy and its catalogue rule, and a short name comes back expanded. agent names the running agent the model is for, or nil for a launch.
func AdmitModel(ctx context.Context, out *output.Output, services types.DaemonClient, harness types.AdapterId, model string, agent orchd.Optional[string]) (admittedModel, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return admittedModel{}, err
	}
	timeout := settings.Timeouts.AdapterCommandMS
	admitted, err := commands.AskDaemon(ctx, out, services, wire.AdmitModelCall(wire.AdmitModelParams{Harness: harness, Model: model, Agent: agent}), &timeout)
	if err != nil {
		return admittedModel{}, refusal.NewSpawnRefusalError(err.Error())
	}
	return admitted, nil
}

// deliverModelPin pins one agent's model once it is up. A start-up signal holds the pin until the agent comes up, so a
// fresh spawn does not race its bridge; a nil signal, for a harness with none or an agent already running, sets the
// model at once. It returns the refusal reason, or nil on success.
func deliverModelPin(ctx context.Context, services types.DaemonClient, key, model string, startup orchd.Optional[orchd.StartupSignal]) orchd.Optional[string] {
	if startup.Set {
		up, err := AgentCameUp(ctx, services, key, startup.Value)
		if err != nil {
			return orchd.Some(err.Error())
		}
		if !up {
			return orchd.Some(key + " did not come up")
		}
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return orchd.Some(err.Error())
	}
	caller := identity.CallerCredential(services.Getenv)
	call := wire.SetModelCall(wire.SetModelParams{Caller: &caller, Target: key, Model: model})
	if _, err := client.RpcCall(ctx, string(services.OrchDir), call, settings.Daemon.RequestTimeoutMS); err != nil {
		return orchd.Some(err.Error())
	}
	return orchd.Optional[string]{}
}

// ModelPin is one created agent whose launch model is pinned. Startup is its harness's start-up signal, or nil when it
// has none or the agent is already running.
type ModelPin struct {
	Key      string
	Handle   string
	Name     string
	Model    string
	Thinking types.ThinkingLevel
	Startup  orchd.Optional[orchd.StartupSignal]
}

// PinModels pins every agent to the launch model and returns the refusals as warning text.
// A pin is the last step of a launch whose agents already exist and are registered:
// its failure is a warning the caller reads, never an exit code that tells an
// automated caller to retry a spawn that already created agents.
func PinModels(ctx context.Context, out *output.Output, services types.DaemonClient, logger types.Logger, created []ModelPin) []string {
	// The pin must carry the SAME thinking effort the launch resolved. Pinning the
	// bare model re-set the harness's model and dropped the level, so the agent fell
	// back to the harness's own default and the fleet silently ran at that effort
	// however `defaults.thinking` was configured. Spawn, `orch model` and reset's
	// re-pin all route through the same resolution.
	// `model:level` is the control plane's wire spelling, never a stored shape.
	type pinResult struct {
		handle, name, spec string
		failure            orchd.Optional[string]
	}
	results := make([]pinResult, len(created))
	var group sync.WaitGroup
	for i, pin := range created {
		group.Add(1)
		go func() {
			defer group.Done()
			thinking := string(pin.Thinking)
			spec := policy.ModelSpec(pin.Model, orchd.Some(thinking))
			results[i] = pinResult{handle: pin.Handle, name: pin.Name, spec: spec, failure: deliverModelPin(ctx, services, pin.Key, spec, pin.Startup)}
		}()
	}
	group.Wait()
	warnings := []string{}
	for _, result := range results {
		if result.failure.Set && result.failure.Value != "" {
			warnings = append(warnings, fmt.Sprintf("could not pin %s (%s) to %s: %s", result.name, result.handle, result.spec, result.failure.Value))
		}
	}
	for _, warning := range warnings {
		logger.Warn("spawn.model-pin-failed", orchlog.Text("warning", warning))
		out.Print(fmt.Sprintf("warning: %s\n", warning))
	}
	return warnings
}

// RefuseModelChange refuses a model change a running session cannot take: such a harness keeps the model it launched on.
func RefuseModelChange(harness types.AdapterId, admitted admittedModel, launched orchd.Optional[string], model string) error {
	if admitted.TakesModel || launched.Value == "" || launched.Value == model {
		return nil
	}
	return refusal.NewSpawnRefusalError(fmt.Sprintf("%s cannot change a running session's model (%s); spawn a new agent on %s", harness, launched.Value, model))
}
