package lifecycle

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// reloadResult is the outcome of one reload or restart target.
type reloadResult struct {
	Handle string                 `json:"handle"`
	OK     bool                   `json:"ok"`
	Reason orchd.Optional[string] `json:"reason,omitzero"`
}

// lifecycleWaitMs is how long a reload or restart may take in orchd: a reload waits once on the agent's bridge;
// a restart waits on the old harness to quit and the new one to come up.
func lifecycleWaitMs(services types.DaemonClient, request orchd.LifecycleRequest) (int64, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return 0, err
	}
	readyMs := settings.Timeouts.ResetReadyMS
	verb, err := request.Kind()
	if err != nil {
		return 0, err
	}
	if verb == orchd.LifecycleRequestKindRestart {
		readyMs *= 2
	}
	hostTimeout, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return 0, err
	}
	return readyMs + hostTimeout, nil
}

type relaunched struct {
	name    string
	label   string
	outcome wire.LifecycleResult
}

// relaunch resolves one target, refuses a foreign holder, and has orchd reload or restart it where it runs.
func relaunch(ctx context.Context, out *output.Output, services types.Services, self commands.CallerSelf, target string, steal bool, request orchd.LifecycleRequest) (relaunched, error) {
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveOwnedLifecycle(ctx, out, client, self, target, steal)
	if err != nil {
		return relaunched{}, err
	}
	wait, err := lifecycleWaitMs(client, request)
	if err != nil {
		return relaunched{}, err
	}
	outcome, err := commands.WriteRpc(ctx, out, client, wire.LifecycleCall(wire.LifecycleParams{Target: resolved.Key, Request: request}), types.WriteGovernance{Steal: steal}, &wait)
	if err != nil {
		return relaunched{}, err
	}
	return relaunched{name: commands.LifecycleTargetName(resolved), label: commands.PlaceLabel(resolved), outcome: outcome}, nil
}

func reloadOne(ctx context.Context, out *output.Output, services types.Services, self commands.CallerSelf, target string, steal bool) reloadResult {
	request, err := orchd.NewLifecycleRequestReload(orchd.LifecycleRequestReload{Verb: orchd.Reload})
	if err != nil {
		reason := err.Error()
		return reloadResult{Handle: target, OK: false, Reason: orchd.Some(reason)}
	}
	done, err := relaunch(ctx, out, services, self, target, steal, request)
	if err != nil {
		reason := err.Error()
		return reloadResult{Handle: target, OK: false, Reason: orchd.Some(reason)}
	}
	if done.outcome.Ok {
		return reloadResult{Handle: done.label, OK: true}
	}
	reason := done.outcome.Reason.Else("reload failed").Value
	return reloadResult{Handle: done.label, OK: false, Reason: orchd.Some(reason)}
}

func reportReloads(out *output.Output, results []reloadResult, asJSON bool) error {
	ok := 0
	for _, result := range results {
		if result.OK {
			ok++
		}
	}
	if asJSON {
		out.Print(orchjson.Text(struct {
			Results  []reloadResult `json:"results"`
			OK       int            `json:"ok"`
			Total    int            `json:"total"`
			Hard     bool           `json:"hard"`
			Signaled string         `json:"signaled"`
		}{results, ok, len(results), false, "settings"}, false) + "\n")
	} else {
		for _, result := range results {
			if result.OK {
				out.Print("RELOADED " + result.Handle + "\n")
			} else {
				out.Print("FAILED " + result.Handle + ": " + result.Reason.Else("reload failed").Value + "\n")
			}
		}
		out.Print("SIGNALED settings\n")
	}
	// The exit code is set, never exited on: the json above is buffered, so
	// exiting here truncates the very payload a caller reads to find out WHICH
	// target failed.
	if ok != len(results) {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}

// CmdReload is `orch reload`: live-reload code after a rebuild.
func CmdReload(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	required, err := lifecycleCall(ctx, out, commands.DaemonClientOf(services), "reload", args)
	if err != nil {
		return err
	}
	asJSON, steal, self, targets := required.json, required.steal, required.self, required.Targets
	client := commands.DaemonClientOf(services)
	results := []reloadResult{}
	// orchd reloads each agent where it runs, redeploying that harness's stale shims there first.
	for _, target := range targets {
		results = append(results, reloadOne(ctx, out, services, self, target, steal))
	}
	if _, err := commands.AskDaemon(ctx, out, client, wire.SettingsReloadCall(), nil); err != nil {
		return err
	}
	return reportReloads(out, results, asJSON)
}

// restartRequest is the restart request every target gets: the harness and model the caller named.
func restartRequest(selection types.AgentFlags, form orchd.Optional[orchd.FormId]) (orchd.LifecycleRequest, error) {
	return orchd.NewLifecycleRequestRestart(orchd.LifecycleRequestRestart{Verb: orchd.Restart, Harness: selection.AdapterFlag, Model: selection.ModelFlag, Thinking: selection.ThinkingFlag, Form: form})
}

// restartLine is what a restart prints for one agent: the bridge line when a bridge came back, else its form.
func restartLine(name string, outcome wire.LifecycleResult) string {
	if outcome.Bridge {
		return name + ": bridge live.\n"
	}
	if !outcome.Form.Set {
		return "restarted " + name + ".\n"
	}
	return fmt.Sprintf("restarted %s in the %v form.\n", name, outcome.Form.Value)
}

// restartOneTarget relaunches one target, prints its line for a text run, and reports whether it restarted.
func restartOneTarget(ctx context.Context, out *output.Output, services types.Services, required requiredTargets, target string, request orchd.LifecycleRequest) (reloadResult, bool) {
	done, err := relaunch(ctx, out, services, required.self, target, required.steal, request)
	if err != nil {
		reason := err.Error()
		if !required.json {
			out.Print("FAILED " + target + ": " + reason + "\n")
		}
		return reloadResult{Handle: target, OK: false, Reason: orchd.Some(reason)}, false
	}
	if !required.json && done.outcome.Command.Set {
		out.Print(fmt.Sprintf("Restarting %s (%s)...\n", done.name, done.outcome.Command.Value))
	}
	if done.outcome.Ok {
		if !required.json {
			out.Print(restartLine(done.name, done.outcome))
		}
		return reloadResult{Handle: target, OK: true}, true
	}
	reason := done.outcome.Reason.Else("restart failed").Value
	services.Logger.Error("lifecycle.restart-failed", orchlog.Text("target", target), orchlog.Text("error", reason))
	out.Print(done.name + ": " + reason + "\n")
	return reloadResult{Handle: target, OK: false, Reason: orchd.Some("restart failed")}, false
}

// CmdRestart is `orch restart`: relaunch the harness process.
func CmdRestart(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	required, err := requireLifecycleTargets(ctx, out, commands.DaemonClientOf(services), "restart", args)
	if err != nil {
		return err
	}
	form, err := spawn.FormFlag(required.Invocation)
	if err != nil {
		return err
	}
	request, err := restartRequest(required.selection, form)
	if err != nil {
		return err
	}
	results := []reloadResult{}
	ok := 0
	for _, target := range required.Targets {
		result, restarted := restartOneTarget(ctx, out, services, required, target, request)
		if restarted {
			ok++
		}
		results = append(results, result)
	}
	if required.json {
		out.Print(orchjson.Text(struct {
			Results []reloadResult `json:"results"`
			Targets []string       `json:"targets"`
			OK      int            `json:"ok"`
			Total   int            `json:"total"`
			Hard    bool           `json:"hard"`
		}{results, required.Targets, ok, len(required.Targets), true}, false) + "\n")
	} else {
		out.Print(fmt.Sprintf("%d/%d restarted.\n", ok, len(required.Targets)))
	}
	// The exit code is set, never exited on: same rule as reload above.
	if ok != len(required.Targets) {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}
