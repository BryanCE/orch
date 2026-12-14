package lifecycle

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ReloadResult is the outcome of one reload or restart target.
type ReloadResult struct {
	Handle string  `json:"handle"`
	OK     bool    `json:"ok"`
	Reason *string `json:"reason,omitempty"`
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
func relaunch(ctx context.Context, services types.Services, self commands.CallerSelf, target string, steal bool, request orchd.LifecycleRequest) (relaunched, error) {
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveOwnedLifecycle(ctx, client, self, target, steal)
	if err != nil {
		return relaunched{}, err
	}
	wait, err := lifecycleWaitMs(client, request)
	if err != nil {
		return relaunched{}, err
	}
	outcome, err := commands.WriteRpc[wire.LifecycleResult](ctx, client, "lifecycle", struct {
		Target  string                 `json:"target"`
		Request orchd.LifecycleRequest `json:"request"`
	}{resolved.Key, request}, types.WriteGovernance{Steal: steal}, &wait)
	if err != nil {
		return relaunched{}, err
	}
	return relaunched{name: commands.LifecycleTargetName(resolved), label: commands.PlaceLabel(resolved), outcome: outcome}, nil
}

func reasonOf(reason *string, fallback string) string {
	if reason != nil {
		return *reason
	}
	return fallback
}

func reloadOne(ctx context.Context, services types.Services, self commands.CallerSelf, target string, steal bool) ReloadResult {
	request, err := orchd.NewLifecycleRequestReload(orchd.LifecycleRequestReload{Verb: orchd.Reload})
	if err != nil {
		reason := util.ErrorMessage(err)
		return ReloadResult{Handle: target, OK: false, Reason: &reason}
	}
	done, err := relaunch(ctx, services, self, target, steal, request)
	if err != nil {
		reason := util.ErrorMessage(err)
		return ReloadResult{Handle: target, OK: false, Reason: &reason}
	}
	if done.outcome.Ok {
		return ReloadResult{Handle: done.label, OK: true}
	}
	reason := reasonOf(done.outcome.Reason, "reload failed")
	return ReloadResult{Handle: done.label, OK: false, Reason: &reason}
}

func reportReloads(results []ReloadResult, asJSON bool) {
	ok := 0
	for _, result := range results {
		if result.OK {
			ok++
		}
	}
	if asJSON {
		commands.WriteStdout(orchjson.Text(struct {
			Results  []ReloadResult `json:"results"`
			OK       int            `json:"ok"`
			Total    int            `json:"total"`
			Hard     bool           `json:"hard"`
			Signaled string         `json:"signaled"`
		}{results, ok, len(results), false, "settings"}, false) + "\n")
	} else {
		for _, result := range results {
			if result.OK {
				commands.WriteStdout("RELOADED " + result.Handle + "\n")
			} else {
				commands.WriteStdout("FAILED " + result.Handle + ": " + util.ErrorMessage(reasonOf(result.Reason, "reload failed")) + "\n")
			}
		}
		commands.WriteStdout("SIGNALED settings\n")
	}
	// The exit code is set, never exited on: the JSON above is buffered, so
	// exiting here truncates the very payload a caller reads to find out WHICH
	// target failed.
	if ok != len(results) {
		commands.ExitCode = 1
	}
}

// CmdReload is `orch reload`: live-reload code after a rebuild.
func CmdReload(ctx context.Context, services types.Services, args []string) error {
	required, err := LifecycleCall(ctx, commands.DaemonClientOf(services), "reload", args)
	if err != nil {
		return err
	}
	asJSON, steal, self, targets := required.JSON, required.Steal, required.Self, required.Targets
	client := commands.DaemonClientOf(services)
	results := []ReloadResult{}
	// orchd reloads each agent where it runs, redeploying that harness's stale shims there first.
	for _, target := range targets {
		results = append(results, reloadOne(ctx, services, self, target, steal))
	}
	if _, err := commands.AskDaemon[wire.SettingsReloadResult](ctx, client, "settings-reload", nil, nil); err != nil {
		return err
	}
	reportReloads(results, asJSON)
	return nil
}

// restartRequest is the restart request every target gets: the harness and model the caller named.
func restartRequest(selection types.AgentFlags, form *types.FormId) (orchd.LifecycleRequest, error) {
	return orchd.NewLifecycleRequestRestart(orchd.LifecycleRequestRestart{Verb: orchd.Restart, Harness: selection.AdapterFlag, Model: selection.ModelFlag, Thinking: selection.ThinkingFlag, Form: form})
}

// restartLine is what a restart prints for one agent: the bridge line when a bridge came back, else its form.
func restartLine(name string, outcome wire.LifecycleResult) string {
	if outcome.Bridge {
		return name + ": bridge live.\n"
	}
	if outcome.Form == nil {
		return "restarted " + name + ".\n"
	}
	return fmt.Sprintf("restarted %s in the %v form.\n", name, *outcome.Form)
}

// CmdRestart is `orch restart`: relaunch the harness process.
func CmdRestart(ctx context.Context, services types.Services, args []string) error {
	required, err := RequireLifecycleTargets(ctx, commands.DaemonClientOf(services), "restart", args)
	if err != nil {
		return err
	}
	form, err := spawn.FormFlag(required.Invocation)
	if err != nil {
		return err
	}
	request, err := restartRequest(required.Selection, form)
	if err != nil {
		return err
	}
	results := []ReloadResult{}
	ok := 0
	for _, target := range required.Targets {
		done, err := relaunch(ctx, services, required.Self, target, required.Steal, request)
		if err != nil {
			reason := util.ErrorMessage(err)
			results = append(results, ReloadResult{Handle: target, OK: false, Reason: &reason})
			if !required.JSON {
				commands.WriteStdout("FAILED " + target + ": " + reason + "\n")
			}
			continue
		}
		if !required.JSON && done.outcome.Command != nil {
			commands.WriteStdout(fmt.Sprintf("Restarting %s (%s)...\n", done.name, *done.outcome.Command))
		}
		if done.outcome.Ok {
			ok++
			results = append(results, ReloadResult{Handle: target, OK: true})
			if !required.JSON {
				commands.WriteStdout(restartLine(done.name, done.outcome))
			}
			continue
		}
		reason := reasonOf(done.outcome.Reason, "restart failed")
		services.Logger.Error("lifecycle.restart-failed", orchlog.Fields(map[string]any{"target": target, "error": reason}), nil)
		failed := "restart failed"
		results = append(results, ReloadResult{Handle: target, OK: false, Reason: &failed})
		commands.WriteStdout(done.name + ": " + reason + "\n")
	}
	if required.JSON {
		commands.WriteStdout(orchjson.Text(struct {
			Results []ReloadResult `json:"results"`
			Targets []string       `json:"targets"`
			OK      int            `json:"ok"`
			Total   int            `json:"total"`
			Hard    bool           `json:"hard"`
		}{results, required.Targets, ok, len(required.Targets), true}, false) + "\n")
	} else {
		commands.WriteStdout(fmt.Sprintf("%d/%d restarted.\n", ok, len(required.Targets)))
	}
	// The exit code is set, never exited on: same rule as reload above.
	if ok != len(required.Targets) {
		commands.ExitCode = 1
	}
	return nil
}
