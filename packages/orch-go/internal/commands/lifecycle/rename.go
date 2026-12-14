package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// RenamedLine says an agent was renamed, and whether its pane border followed.
func RenamedLine(oldName, newName string, outcome orchd.RenameResult) string {
	chrome := ""
	if outcome.Chrome == "failed" {
		chrome = " (pane border NOT updated)"
	}
	return fmt.Sprintf("Renamed %s %s %s%s.", oldName, util.ARROW, newName, chrome)
}

// RenameAgent renames an agent: orchd writes the new name into orch's registry, then the agent's
// environment SHOWS it, where the agent runs. One on another host is renamed by that host's orchd, in its
// own store and pane.
//
// A name is ONE piece of display metadata: the border follows the name in the same verb, never
// a second `--pane` invocation. orch's own name write commits FIRST and alone; a border that could
// not follow is reported and never rewrites whether the rename happened.
func RenameAgent(ctx context.Context, services types.DaemonClient, resolved commands.ResolvedLifecycle, name string, gov types.WriteGovernance) (*orchd.RenameResult, error) {
	key := resolved.Key
	if resolved.View == nil {
		services.Logger.Error("rename.unmanaged-agent", orchlog.Fields(map[string]any{"target": key}), nil)
		fmt.Fprintf(os.Stdout, "orch rename: %s is not an orch-spawned agent; use --pane to relabel the pane.\n", key)
		return nil, nil
	}
	hostTimeout, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return nil, err
	}
	outcome, err := commands.CallDaemon[orchd.RenameResult](ctx, services, "rename", map[string]any{"target": key, "name": name}, gov, &hostTimeout)
	if err != nil {
		return nil, err
	}
	if outcome.Chrome == "failed" {
		reason := "unknown error"
		if outcome.ChromeError != nil {
			reason = *outcome.ChromeError
		}
		fmt.Fprintf(os.Stdout, "orch rename: named \"%s\", but the pane border was not updated: %s\n", name, reason)
	}
	return &outcome, nil
}

func writeRenameOutput(targetName, handle, key, name string, paneLabel, asJSON bool, outcome orchd.RenameResult, view *orchd.AgentView) {
	chrome := ""
	if outcome.Chrome == "failed" {
		chrome = " (pane border NOT updated)"
	}
	switch {
	case asJSON:
		fmt.Fprint(os.Stdout, orchjson.Text(struct {
			Target      string  `json:"target"`
			Key         string  `json:"key"`
			Name        string  `json:"name"`
			PaneLabel   bool    `json:"paneLabel"`
			Renamed     bool    `json:"renamed"`
			Chrome      string  `json:"chrome"`
			ChromeError *string `json:"chromeError"`
		}{handle, key, name, paneLabel, true, string(outcome.Chrome), outcome.ChromeError}, false)+"\n")
	case !paneLabel && view != nil:
		fmt.Fprintf(os.Stdout, "%s\n", RenamedLine(targetName, name, outcome))
	case paneLabel:
		fmt.Fprintf(os.Stdout, "Set %s's pane label to \"%s\"%s.\n", targetName, name, chrome)
	default:
		fmt.Fprintf(os.Stdout, "%s %s named \"%s\"%s.\n", handle, util.ARROW, name, chrome)
	}
}

// labelPane asks orchd to label the pane where the agent runs.
func labelPane(ctx context.Context, services types.DaemonClient, key, name string, steal bool) (*orchd.RenameResult, error) {
	hostTimeout, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return nil, err
	}
	action, err := orchd.NewPaneActionLabel(orchd.PaneActionLabel{Kind: orchd.Label, Label: name})
	if err != nil {
		return nil, err
	}
	raw, err := commands.CallDaemon[json.RawMessage](ctx, services, "agent-pane", struct {
		Target string           `json:"target"`
		Action orchd.PaneAction `json:"action"`
	}{key, action}, types.WriteGovernance{Steal: steal}, &hostTimeout)
	if err != nil {
		return nil, err
	}
	var labelled struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &labelled); err != nil {
		return nil, err
	}
	if labelled.Kind == "answer" {
		return nil, errors.New("target environment has no pane naming role")
	}
	return &orchd.RenameResult{Chrome: "renamed"}, nil
}

// CmdRename is `orch rename`.
func CmdRename(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("rename", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	paneLabel := flags.Has("--pane")
	asJSON := flags.Has("--json")
	steal := flags.Has("--steal")
	target, name, err := commands.TwoWords(invocation)
	if err != nil {
		return err
	}
	client := types.DaemonClient{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}
	self, err := commands.WhoAmI(ctx, client)
	if err != nil {
		return err
	}
	resolved, err := commands.ResolveLifecycle(ctx, client, target)
	if err != nil {
		return err
	}
	handle := commands.PlaceLabel(resolved)
	targetName := handle
	if resolved.View != nil {
		targetName = shared.DisplayName(&resolved.View.Name, resolved.Key)
	}
	if err := commands.RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, steal); err != nil {
		return err
	}
	key := resolved.Key
	// Renaming an agent moves a label only: orch's registry owns the name, the
	// identity key never changes, and every session/daemon route survives it.
	// --pane relabels the backend's pane chrome instead and leaves the name alone.
	var outcome *orchd.RenameResult
	if paneLabel {
		// `--pane` is for deliberately giving the border something DIFFERENT. It
		// leaves orch's name alone; it is never the price of a correct display.
		// orchd labels the pane where the agent runs.
		outcome, err = labelPane(ctx, client, key, name, steal)
	} else {
		outcome, err = RenameAgent(ctx, client, resolved, name, types.WriteGovernance{Steal: steal})
	}
	if err != nil {
		return refusal.Die("orch rename: " + util.ErrorMessage(err))
	}
	if outcome == nil {
		return refusal.Die(fmt.Sprintf("Could not rename %s.", targetName))
	}
	writeRenameOutput(targetName, handle, key, name, paneLabel, asJSON, *outcome, resolved.View)
	return nil
}
