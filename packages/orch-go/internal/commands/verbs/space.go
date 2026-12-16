package verbs

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// `orch space` is orch's OWN grouping of work.
//
// A space is user-created, optional and identified by a name orch owns. It is
// NOT a plexer's workspace: creating, renaming, listing and deleting one are
// orchd's writes and work in every environment, including one with no screen.
//
// A plexer may additionally HOLD that space: a home. orchd drives it in the
// plexer settings name, on this machine. The coordinate it hands back is
// recorded by orchd and is never displayed (E10).
//
// Only `focus` genuinely needs the home, so only `focus` can be answered with an
// absence, and that answer names the space and the verb (E14) and exits zero.

func emit[T any](out *output.Output, value T, text string, asJSON bool) {
	if asJSON {
		out.Print(orchjson.Text(value, false) + "\n")
		return
	}
	out.Print(text + "\n")
}

func listSpaces(ctx context.Context, out *output.Output, services types.DaemonClient, asJSON bool) error {
	listed, err := commands.AskDaemon(ctx, out, services, wire.SpacesCall(), nil)
	if err != nil {
		return err
	}
	spaces := make([]orchd.SpaceListRow, len(listed.Spaces))
	for i, space := range listed.Spaces {
		spaces[i] = orchd.SpaceListRow{Id: space.Id, Name: space.Name, Home: space.Home.Set}
	}
	if asJSON {
		output := orchd.SpaceListOutput{Spaces: spaces}
		out.Print(orchjson.Text(output, true) + "\n")
		return nil
	}
	if len(spaces) == 0 {
		out.Print("No spaces.\n")
		return nil
	}
	for _, space := range spaces {
		out.Print(space.Name + "\n")
	}
	return nil
}

func createSpace(ctx context.Context, out *output.Output, services types.DaemonClient, name string, asJSON bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	created, err := commands.CallDaemon(ctx, out, services, wire.SpaceCreateCall(wire.SpaceCreateParams{Name: name, Cwd: cwd}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	output := orchd.SpaceCreateOutput{Space: orchd.SpaceRow{Id: created.Id, Name: created.Name}, Home: created.Home}
	emit(out, output, `Created space "`+name+`".`, asJSON)
	return nil
}

func renameSpace(ctx context.Context, out *output.Output, services types.DaemonClient, target, name string, asJSON bool) error {
	renamed, err := commands.CallDaemon(ctx, out, services, wire.SpaceRenameCall(wire.SpaceRenameParams{Target: target, Name: name}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	output := orchd.SpaceRenameOutput{Space: orchd.SpaceRow{Id: renamed.Id, Name: name}, Renamed: orchd.SpaceRenameOutputRenamedTrue, Home: renamed.Home}
	emit(out, output, `Renamed space "`+renamed.PreviousName+`" to "`+name+`".`, asJSON)
	return nil
}

func deleteSpace(ctx context.Context, out *output.Output, services types.DaemonClient, target string, asJSON bool) error {
	// orchd refuses an occupied space before any plexer window closes.
	deleted, err := commands.CallDaemon(ctx, out, services, wire.SpaceDeleteCall(wire.SpaceDeleteParams{Target: target}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	output := orchd.SpaceDeleteOutput{Space: orchd.SpaceRow{Id: deleted.Id, Name: deleted.Name}, Deleted: orchd.SpaceDeleteOutputDeletedTrue, Home: deleted.Home}
	emit(out, output, `Deleted space "`+deleted.Name+`".`, asJSON)
	return nil
}

func focusSpace(ctx context.Context, out *output.Output, services types.DaemonClient, target string, asJSON bool) error {
	result, err := commands.AskDaemon(ctx, out, services, wire.SpaceFocusCall(wire.SpaceFocusParams{Target: target}), nil)
	if err != nil {
		return err
	}
	variant, err := result.Variant()
	if err != nil {
		return err
	}
	switch outcome := variant.(type) {
	case orchd.EnvironmentAnswer:
		// An absence is an answer to whoever asked, never a failure (E14).
		emit(out, result, outcome.Text, asJSON)
		return nil
	case orchd.SpaceFocusResultFocused:
		output := orchd.SpaceFocusOutput{Space: orchd.SpaceRow{Id: outcome.Space.Id, Name: outcome.Space.Name}, Focused: orchd.SpaceFocusOutputFocusedTrue}
		emit(out, output, `Focused space "`+outcome.Space.Name+`".`, asJSON)
		return nil
	}
	return fmt.Errorf("space-focus outcome is not answer or focused")
}

// runSpace runs one `orch space` subcommand. Refusals are returned; CmdSpace is the single place that
// turns one into an exit code.
func runSpace(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	invocation, asJSON, err := commands.ParseCommandJson("space", args)
	if err != nil {
		return err
	}
	switch invocation.Command.Name {
	case "create", "rename", "delete", "focus":
		first, err := commands.FirstPositional(invocation)
		if err != nil {
			return err
		}
		switch invocation.Command.Name {
		case "create":
			return createSpace(ctx, out, services, first, asJSON)
		case "rename":
			second, err := requiredWord(invocation, 1)
			if err != nil {
				return err
			}
			return renameSpace(ctx, out, services, first, second, asJSON)
		case "delete":
			return deleteSpace(ctx, out, services, first, asJSON)
		default:
			return focusSpace(ctx, out, services, first, asJSON)
		}
	default:
		if len(invocation.Positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
		}
		return listSpaces(ctx, out, services, asJSON)
	}
}

// CmdSpace is `orch space`.
func CmdSpace(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	if err := runSpace(ctx, out, commands.DaemonClientOf(services), args); err != nil {
		return refusal.Die(err.Error())
	}
	return nil
}
