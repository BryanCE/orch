package index

// `orch spawn` and `orch tile`: the CLI parses, asks orchd to launch, and reports. orchd admits
// the launch, places it in the caller's plexer, makes worktrees and starts every agent.

import (
	"context"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"os"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// daemonClientOf is the part of the services a daemon call needs.
func daemonClientOf(services types.Services) types.DaemonClient {
	return types.DaemonClient{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger}
}

// AnswerNoEnvironmentRole says that an environment without the role a command needs cannot do it.
// That is an ANSWER with exit 0, never an error and never a silent empty result.
func AnswerNoEnvironmentRole(asJSON bool, text string) {
	answer := struct {
		Outcome string `json:"outcome"`
		Reason  string `json:"reason"`
		Text    string `json:"text"`
	}{"answer", "no-environment-role", text}
	if asJSON {
		commands.Stdout.Print(orchjson.Text(answer, false) + "\n")
		return
	}
	commands.Stdout.Print(fmt.Sprintf("%s\n", answer.Text))
}

// LaunchBudgetMs is how long orchd may take to launch: each agent's harness command, and its worktree when asked.
func LaunchBudgetMs(settings types.OrchSettings, agents int, worktree bool) int64 {
	each := settings.Timeouts.AdapterCommandMS
	if worktree {
		each += settings.Worktrees.TimeoutMs
	}
	return int64(agents) * each
}

// ReportSpawned reports a launched fleet: what orchd noted, then each agent as it comes up, its model pin and its launch prompt.
func ReportSpawned(ctx context.Context, services types.Services, request spawn.SpawnRequest, spawned Spawned) error {
	writeNotes(spawned.Notes)
	if spawned.Headless {
		return reportHeadlessSpawn(ctx, daemonClientOf(services), request, spawned)
	}
	self, err := commands.WhoAmI(ctx, daemonClientOf(services))
	if err != nil {
		return err
	}
	return reportSpawnResults(ctx, daemonClientOf(services), self, request, spawned)
}

// launchResponse writes a launch call to orchd and returns its typed result.
func launchResponse[R any](ctx context.Context, services types.Services, call wire.Call[R], budget int64) (R, error) {
	return commands.WriteRpc(ctx, daemonClientOf(services), call, types.WriteGovernance{}, &budget)
}

func executeSpawn(ctx context.Context, services types.Services, request spawn.SpawnRequest) error {
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	params := request.Params
	budget := LaunchBudgetMs(settings, len(params.Agents), params.Worktree != nil)
	result, err := launchResponse(ctx, services, wire.SpawnCall(params), budget)
	if err != nil {
		return err
	}
	kind, err := result.Kind()
	if err != nil {
		return err
	}
	switch kind {
	case orchd.SpawnResultKindAnswer:
		answer, err := result.AsAnswer()
		if err != nil {
			return err
		}
		AnswerNoEnvironmentRole(request.JSON, answer.Text)
		return nil
	case orchd.SpawnResultKindSpawned:
		spawned, err := result.AsSpawned()
		if err != nil {
			return err
		}
		return ReportSpawned(ctx, services, request, spawned)
	default:
		return fmt.Errorf("orchd answered spawn with an unknown outcome %q", kind)
	}
}

// CmdSpawn is `orch spawn`.
func CmdSpawn(ctx context.Context, services types.Services, args []string) error {
	flags, err := spawn.ParseSpawnFlags(args)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	request, err := spawn.ResolveSpawnSettings(flags, settings)
	if err != nil {
		return err
	}
	return executeSpawn(ctx, services, request)
}

// tileNames is the tab `orch tile` fills and the name of the agent it adds. Tile CREATES an agent, so it
// names one too: an agent called `tile-3` says nothing about the slice it holds.
func tileNames(invocation cli.Invocation) (target, name string, err error) {
	if len(invocation.Positional) < 2 || invocation.Positional[0] == "" || invocation.Positional[1] == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	target, requested := invocation.Positional[0], invocation.Positional[1]
	names, err := spawn.ResolveSpawnNames(cli.CommandAt{Command: invocation.Command, Path: invocation.Path}, []string{requested})
	if err != nil {
		return "", "", err
	}
	return target, names[0], nil
}

// padEnd pads text to width UTF-16 code units, the way JavaScript's padEnd does.
func padEnd(text string, width int) string {
	for length := len(utf16.Encode([]rune(text))); length < width; length++ {
		text += " "
	}
	return text
}

func utf16Length(text string) int { return len(utf16.Encode([]rune(text))) }

// reportTiled reports the tiled agent, and the tab's tiling when a person reads it.
func reportTiled(asJSON bool, tiled orchd.TileResultTiled) {
	agent := tiled.Agent
	if asJSON {
		commands.Stdout.Print(orchjson.Text(struct {
			Handle string `json:"handle"`
			Key    string `json:"key"`
			Name   string `json:"name"`
			Tab    string `json:"tab"`
			Added  bool   `json:"added"`
		}{agent.Handle, agent.Key, agent.Name, tiled.Tab, true}, false) + "\n")
		return
	}
	commands.Stdout.Print(fmt.Sprintf("Added %s (%s) to group %s running %s.\n", agent.Handle, agent.Name, tiled.Tab, agent.Harness))
	commands.Stdout.Print("\nFinal tiling:\n")
	first, second := 4, 4
	for _, row := range tiled.Layout {
		first = max(first, utf16Length(row.Handle))
		second = max(second, utf16Length(row.Name))
	}
	for _, row := range tiled.Layout {
		commands.Stdout.Print(fmt.Sprintf("  %s  %s  %s\n", padEnd(row.Handle, first), padEnd(row.Name, second), row.Size))
	}
}

// CmdTile is `orch tile`.
func CmdTile(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("tile", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	asJSON := flags.Has("--json")
	launch := commands.AgentFlags(flags)
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	agent, err := spawn.ResolveLaunchAgent(launch, settings)
	if err != nil {
		return err
	}
	target, name, err := tileNames(invocation)
	if err != nil {
		return err
	}
	worktree, err := spawn.ResolveWorktreeIntent(cli.CommandAt{Command: invocation.Command, Path: invocation.Path}, spawn.WorktreeFlagsOf(flags), settings)
	if err != nil {
		return err
	}
	dir, given := flags.Value("--dir")
	directory, err := tileDirectory(dir, given)
	if err != nil {
		return err
	}
	params := wire.TileParams{
		Tab:    target,
		Agent:  orchd.TileAgent{Harness: agent.Harness, Model: agent.Model, Name: name, Thinking: agent.Thinking},
		Plexer: launch.BackendFlag,
		Cwd:    directory,
	}
	if worktree != nil {
		params.Worktree = &orchd.SpawnWorktree{Provider: worktree.Provider}
	}
	budget := LaunchBudgetMs(settings, 1, worktree != nil)
	result, err := launchResponse(ctx, services, wire.TileCall(params), budget)
	if err != nil {
		return err
	}
	return reportTileResult(ctx, services, result, asJSON)
}

// tileDirectory is the --dir the caller gave, or the working directory when none was given.
func tileDirectory(dir string, given bool) (string, error) {
	if given {
		return dir, nil
	}
	return os.Getwd()
}

// reportTileResult reports a tile answer, or a tiled placement and pins its model when the harness takes one.
func reportTileResult(ctx context.Context, services types.Services, result wire.TileResult, asJSON bool) error {
	kind, err := result.Kind()
	if err != nil {
		return err
	}
	switch kind {
	case orchd.TileResultKindAnswer:
		answer, err := result.AsAnswer()
		if err != nil {
			return err
		}
		AnswerNoEnvironmentRole(asJSON, answer.Text)
		return nil
	case orchd.TileResultKindTiled:
		// The tiled outcome continues below.
	default:
		return fmt.Errorf("orchd answered tile with an unknown outcome %q", kind)
	}
	tiled, err := result.AsTiled()
	if err != nil {
		return err
	}
	reportTiled(asJSON, tiled)
	// A harness that cannot change a running session's model launched on it already.
	if tiled.Harness.TakesModel {
		spawn.PinModels(ctx, daemonClientOf(services), services.Logger, pinTargets([]spawnedAgent{tiled.Agent}, tiled.Harness.Startup))
	}
	return nil
}
