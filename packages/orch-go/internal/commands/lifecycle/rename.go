package lifecycle

import (
	"context"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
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
func RenameAgent(ctx context.Context, out *output.Output, services types.DaemonClient, resolved commands.ResolvedLifecycle, name string, gov types.WriteGovernance) (*orchd.RenameResult, error) {
	key := resolved.Key
	if resolved.View == nil {
		services.Logger.Error("rename.unmanaged-agent", orchlog.Text("target", key))
		out.Print(fmt.Sprintf("orch rename: %s is not an orch-spawned agent; use --pane to relabel the pane.\n", key))
		return nil, nil
	}
	hostTimeout, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return nil, err
	}
	outcome, err := commands.CallDaemon(ctx, out, services, wire.RenameCall(wire.RenameParams{Target: key, Name: name}), gov, &hostTimeout)
	if err != nil {
		return nil, err
	}
	if outcome.Chrome == "failed" {
		reason := "unknown error"
		if outcome.ChromeError.Set {
			reason = outcome.ChromeError.Value
		}
		out.Print(fmt.Sprintf("orch rename: named \"%s\", but the pane border was not updated: %s\n", name, reason))
	}
	return &outcome, nil
}

func writeRenameOutput(out *output.Output, targetName, handle, key, name string, paneLabel, asJSON bool, outcome orchd.RenameResult, view *orchd.AgentView) {
	chrome := ""
	if outcome.Chrome == "failed" {
		chrome = " (pane border NOT updated)"
	}
	switch {
	case asJSON:
		out.Print(orchjson.Text(orchd.RenameOutput{
			Target: handle, Key: key, Name: name, PaneLabel: paneLabel, Renamed: true,
			Chrome: outcome.Chrome, ChromeError: outcome.ChromeError,
		}, false) + "\n")
	case !paneLabel && view != nil:
		out.Print(fmt.Sprintf("%s\n", RenamedLine(targetName, name, outcome)))
	case paneLabel:
		out.Print(fmt.Sprintf("Set %s's pane label to \"%s\"%s.\n", targetName, name, chrome))
	default:
		out.Print(fmt.Sprintf("%s %s named \"%s\"%s.\n", handle, util.ARROW, name, chrome))
	}
}

// labelPane asks orchd to label the pane where the agent runs.
func labelPane(ctx context.Context, out *output.Output, services types.DaemonClient, key, name string, steal bool) (*orchd.RenameResult, error) {
	hostTimeout, err := verbs.HostCallTimeoutMs(services)
	if err != nil {
		return nil, err
	}
	action, err := orchd.NewPaneActionLabel(orchd.PaneActionLabel{Kind: orchd.Label, Label: name})
	if err != nil {
		return nil, err
	}
	reply, err := commands.CallDaemon(ctx, out, services, wire.AgentPaneCall(wire.AgentPaneParams{Target: key, Action: action}), types.WriteGovernance{Steal: steal}, &hostTimeout)
	if err != nil {
		return nil, err
	}
	variant, err := reply.Variant()
	if err != nil {
		return nil, err
	}
	switch outcome := variant.(type) {
	case orchd.PaneAnswer:
		if outcome.Kind == orchd.PaneAnswerKindAnswer {
			return nil, errors.New("target environment has no pane naming role")
		}
	case orchd.PaneOutcomeDone:
	}
	return &orchd.RenameResult{Chrome: "renamed"}, nil
}

// CmdRename is `orch rename`.
func CmdRename(ctx context.Context, out *output.Output, services types.Services, args []string) error {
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
	self, err := commands.WhoAmI(ctx, out, client)
	if err != nil {
		return err
	}
	resolved, err := commands.ResolveLifecycle(ctx, out, client, target)
	if err != nil {
		return err
	}
	handle := commands.PlaceLabel(resolved)
	targetName := handle
	if resolved.View != nil {
		targetName = shared.DisplayName(orchd.Some(resolved.View.Name), resolved.Key)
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
		outcome, err = labelPane(ctx, out, client, key, name, steal)
	} else {
		outcome, err = RenameAgent(ctx, out, client, resolved, name, types.WriteGovernance{Steal: steal})
	}
	if err != nil {
		return refusal.Die("orch rename: " + err.Error())
	}
	if outcome == nil {
		return refusal.Die(fmt.Sprintf("Could not rename %s.", targetName))
	}
	writeRenameOutput(out, targetName, handle, key, name, paneLabel, asJSON, *outcome, resolved.View)
	return nil
}
