package verbs

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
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

type spaceRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func emit(value any, text string, asJSON bool) {
	if asJSON {
		commands.WriteStdout(orchjson.Text(value, false) + "\n")
		return
	}
	commands.WriteStdout(text + "\n")
}

func listSpaces(ctx context.Context, services types.DaemonClient, asJSON bool) error {
	listed, err := commands.AskDaemon(ctx, services, wire.SpacesCall(), nil)
	if err != nil {
		return err
	}
	type listedSpace struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Home bool   `json:"home"`
	}
	spaces := make([]listedSpace, len(listed.Spaces))
	for i, space := range listed.Spaces {
		spaces[i] = listedSpace{ID: space.Id, Name: space.Name, Home: space.Home != nil}
	}
	if asJSON {
		commands.WriteStdout(orchjson.Text(struct {
			Spaces []listedSpace `json:"spaces"`
		}{spaces}, true) + "\n")
		return nil
	}
	if len(spaces) == 0 {
		commands.WriteStdout("No spaces.\n")
		return nil
	}
	for _, space := range spaces {
		commands.WriteStdout(space.Name + "\n")
	}
	return nil
}

func changeSpace[T any](ctx context.Context, services types.DaemonClient, call wire.Call[T]) (T, error) {
	return commands.CallDaemon(ctx, services, call, types.WriteGovernance{}, nil)
}

func createSpace(ctx context.Context, services types.DaemonClient, name string, asJSON bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	created, err := changeSpace(ctx, services, wire.SpaceCreateCall(wire.SpaceCreateParams{Name: name, Cwd: cwd}))
	if err != nil {
		return err
	}
	emit(struct {
		Space spaceRef `json:"space"`
		Home  any      `json:"home"`
	}{spaceRef{created.Id, created.Name}, created.Home}, `Created space "`+name+`".`, asJSON)
	return nil
}

func renameSpace(ctx context.Context, services types.DaemonClient, target, name string, asJSON bool) error {
	renamed, err := changeSpace(ctx, services, wire.SpaceRenameCall(wire.SpaceRenameParams{Target: target, Name: name}))
	if err != nil {
		return err
	}
	emit(struct {
		Space   spaceRef `json:"space"`
		Renamed bool     `json:"renamed"`
		Home    any      `json:"home"`
	}{spaceRef{renamed.Id, name}, true, renamed.Home}, `Renamed space "`+renamed.PreviousName+`" to "`+name+`".`, asJSON)
	return nil
}

func deleteSpace(ctx context.Context, services types.DaemonClient, target string, asJSON bool) error {
	// orchd refuses an occupied space before any plexer window closes.
	deleted, err := commands.CallDaemon(ctx, services, wire.SpaceDeleteCall(wire.SpaceDeleteParams{Target: target}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	emit(struct {
		Space   spaceRef `json:"space"`
		Deleted bool     `json:"deleted"`
		Home    any      `json:"home"`
	}{spaceRef{deleted.Id, deleted.Name}, true, deleted.Home}, `Deleted space "`+deleted.Name+`".`, asJSON)
	return nil
}

func focusSpace(ctx context.Context, services types.DaemonClient, target string, asJSON bool) error {
	result, err := commands.AskDaemon(ctx, services, wire.SpaceFocusCall(wire.SpaceFocusParams{Target: target}), nil)
	if err != nil {
		return err
	}
	kind, err := result.Kind()
	if err != nil {
		return err
	}
	switch kind {
	case orchd.SpaceFocusResultKindAnswer:
		// An absence is an answer to whoever asked, never a failure (E14).
		answer, err := result.AsAnswer()
		if err != nil {
			return err
		}
		emit(result, answer.Text, asJSON)
		return nil
	case orchd.SpaceFocusResultKindFocused:
		focused, err := result.AsFocused()
		if err != nil {
			return err
		}
		space := spaceRef{ID: focused.Space.Id, Name: focused.Space.Name}
		emit(struct {
			Space   spaceRef `json:"space"`
			Focused bool     `json:"focused"`
		}{space, true}, `Focused space "`+space.Name+`".`, asJSON)
		return nil
	default:
		return fmt.Errorf("space-focus outcome %q is not answer or focused", kind)
	}
}

// RunSpace runs one `orch space` subcommand. Refusals are returned; CmdSpace is the single place that
// turns one into an exit code.
func RunSpace(ctx context.Context, services types.DaemonClient, args []string) error {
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
			return createSpace(ctx, services, first, asJSON)
		case "rename":
			second, err := RequiredWord(invocation, 1)
			if err != nil {
				return err
			}
			return renameSpace(ctx, services, first, second, asJSON)
		case "delete":
			return deleteSpace(ctx, services, first, asJSON)
		default:
			return focusSpace(ctx, services, first, asJSON)
		}
	default:
		if len(invocation.Positional) > 0 {
			return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
		}
		return listSpaces(ctx, services, asJSON)
	}
}

// CmdSpace is `orch space`.
func CmdSpace(ctx context.Context, services types.Services, args []string) error {
	if err := RunSpace(ctx, commands.DaemonClientOf(services), args); err != nil {
		return commands.Die(util.ErrorMessage(err))
	}
	return nil
}
