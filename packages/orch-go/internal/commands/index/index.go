// Package index is the CLI's front door: it picks a command's handler and runs it as the caller.
package index

import (
	"context"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"io/fs"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	closecmd "github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle/close"
	spawnindex "github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func usage() {
	commands.WriteStdout(cli.RenderMap(commands.Commands))
}

// HelpTopic is one command's help from its spec and its `help/<name>.md`, or nil for a word no command owns.
func HelpTopic(files fs.FS, word string) *string {
	spec := commands.CommandSpec(word)
	if spec == nil {
		return nil
	}
	topic := cli.RenderTopic(*spec, cli.ReadHelpDoc(files, spec.Name), commands.GlobalFlags)
	return &topic
}

var staleGuardCommands = map[string]bool{
	"spawn": true, "dispatch": true, "close": true, "kill": true, "reset": true, "new": true, "reload": true, "restart": true,
	"queue": true, "work": true, "model": true, "message": true, "detach": true, "adopt": true, "reap": true, "space": true,
}

// registrationExempt is the commands that never dial orchd, plus `status`, which registers itself.
var registrationExempt = map[string]bool{
	"setup": true, "doctor": true, "settings": true, "daemon": true, "logs": true, "models": true, "status": true, "host": true,
	"help": true, "-h": true, "--help": true, "version": true, "-V": true, "--version": true,
}

// runAsCaller records every other command's caller first: a raw terminal gets a row like any session.
func runAsCaller(ctx context.Context, services types.Services, cmd string, handler Handler, args []string) error {
	if !registrationExempt[cmd] {
		if err := commands.RegisterCaller(ctx, commands.DaemonClientOf(services)); err != nil {
			return err
		}
	}
	return handler(ctx, services, args)
}

// preflightSkew refuses writes sent to a live daemon from a stale installed CLI.
func preflightSkew(directory types.OrchDir, argv []string, entrypoint string) ([]string, error) {
	staleOk := false
	sanitized := []string{}
	for _, arg := range argv {
		if arg == "--stale-ok" {
			staleOk = true
			continue
		}
		sanitized = append(sanitized, arg)
	}
	cmd := ""
	if len(sanitized) > 0 {
		cmd = sanitized[0]
	}
	var mutates bool
	if cmd == "queue" {
		mutates = len(sanitized) > 1 && (sanitized[1] == "add" || sanitized[1] == "load" || sanitized[1] == "cancel")
	} else {
		mutates = cmd != "" && staleGuardCommands[cmd]
	}
	if !mutates || staleOk {
		return sanitized, nil
	}
	if skew := client.ReadDaemonCodeSkew(directory, entrypoint); skew != nil {
		return nil, commands.Die("Refusing orch " + cmd + ": daemon hash=" + skew.DaemonHash + " differs from installed hash=" + skew.DiskHash + "; fix: orch daemon reload; override: --stale-ok")
	}
	return sanitized, nil
}

// exemptFromSetupGate is the commands that must keep working before setup has recorded anything. `setup` records the
// composition and `doctor` diagnoses an install that does not work yet - they are how a user
// reaches a configured state, so neither may ever be refused for being unconfigured. `orch settings` is how a person repairs a settings.json that will not load, so the gate that reads settings.json can never be what stops them reaching it.
// `host` is exempt because its far end, `orch host serve`, runs over ssh on a machine
// that may never have been set up, with no terminal to walk a wizard on.
func exemptFromSetupGate(cmd *string) bool {
	if cmd == nil {
		return false
	}
	switch *cmd {
	case "host", "setup", "doctor", "settings", "status", "help", "-h", "--help", "version", "-V", "--version":
		return true
	}
	return false
}

// NeedsFirstRunSetup is true on a clean slate: no selections recorded yet, a TTY to prompt on, and a command that needs them.
// Settings are read only past the exemption: an exempt command is how a person mends a file that
// will not load, so reading it first would refuse them with the very error they came to fix.
func NeedsFirstRunSetup(settingsOf func() (*types.OrchSettings, error), cmd *string, stdinIsTTY bool) (bool, error) {
	if exemptFromSetupGate(cmd) {
		return false, nil
	}
	if !stdinIsTTY {
		return false, nil
	}
	current, err := settingsOf()
	if err != nil {
		return false, err
	}
	return composition.CompositionUnrecorded(current), nil
}

// requestedHelpTopic is the topic `orch <cmd> -h|--help` and `orch help <cmd>` both name.
func requestedHelpTopic(files fs.FS, cmd *string, rest []string) *string {
	if cmd == nil {
		return nil
	}
	if len(rest) > 0 && (rest[0] == "-h" || rest[0] == "--help") {
		return HelpTopic(files, *cmd)
	}
	if *cmd == "help" && len(rest) > 0 {
		return HelpTopic(files, rest[0])
	}
	return nil
}

// Handler runs one command.
type Handler func(ctx context.Context, services types.Services, args []string) error

// reportCommandFailure is the CLI boundary: it reports a failure and sets the process's exit code.
//
// The exit code is set rather than exiting so buffered stdout still
// flushes and no work is severed mid-write; the process ends on its own once the
// command unwinds. Every failure is logged here before it is rendered; refusals
// and unexpected failures follow the same boundary behavior.
func reportCommandFailure(logger types.Logger, err error) {
	logger.Error("command.failed", orchlog.Fields(map[string]any{"error": util.ErrorMessage(err)}), nil)
	commands.WriteStdout(util.ErrorMessage(err) + "\n")
	commands.ExitCode = orchd.ExitCodeFailure
}

func printVersion(version string) Handler {
	return func(_ context.Context, _ types.Services, _ []string) error {
		commands.WriteStdout("orch " + version + "\n")
		return nil
	}
}

func printUsage(_ context.Context, _ types.Services, _ []string) error {
	usage()
	return nil
}

// onDaemon runs a command that needs only what reaches orchd.
func onDaemon(handler func(ctx context.Context, services types.DaemonClient, args []string) error) Handler {
	return func(ctx context.Context, services types.Services, args []string) error {
		return handler(ctx, commands.DaemonClientOf(services), args)
	}
}

// CommandHandlers is the handler of every command word. The prompter answers the commands that ask the person a question.
func CommandHandlers(version string, prompter setup.Prompter, stdinIsTTY bool) map[string]Handler {
	closer := func(ctx context.Context, services types.Services, args []string) error {
		return closecmd.CmdClose(ctx, services, args)
	}
	reap := func(ctx context.Context, services types.Services, args []string) error {
		return commands.CmdReap(ctx, services, args, prompter)
	}
	grant := func(ctx context.Context, services types.Services, args []string) error {
		return commands.CmdGrant(ctx, services, args, commands.DefaultGrantTerminal())
	}
	lock := func(ctx context.Context, services types.Services, args []string) error {
		code, err := commands.CmdLock(ctx, services, args, commands.RunShell)
		if err != nil {
			return err
		}
		commands.ExitCode = code
		return nil
	}
	settingsHandler := func(ctx context.Context, services types.Services, args []string) error {
		return verbs.CmdSettings(ctx, services, args, run.Exec, prompter)
	}
	setupHandler := func(ctx context.Context, services types.Services, args []string) error {
		return CmdSetup(ctx, services, args, prompter, stdinIsTTY)
	}
	return map[string]Handler{
		"status":    status.CmdStatusVerb,
		"events":    verbs.CmdEvents,
		"monitor":   verbs.CmdMonitor,
		"logs":      commands.CmdLogs,
		"notify":    verbs.CmdNotify,
		"questions": verbs.CmdQuestions,
		"whoami":    commands.CmdWhoami,
		"runs":      onDaemon(commands.CmdRuns),
		"queue":     commands.CmdQueue,
		"daemon":    commands.CmdDaemon,
		"doctor":    onDaemon(commands.CmdDoctor),
		"update":    commands.CmdUpdate,
		"work":      commands.CmdWork,
		"review":    CmdReview,
		"result":    verbs.CmdResult,
		"message":   onDaemon(control.CmdMessage),
		"orchs":     commands.CmdOrchs,
		"pipe":      onDaemon(control.CmdPipe),
		"tail":      verbs.CmdTail,
		"session":   verbs.CmdSession,
		"pane":      verbs.CmdPane,
		"spawn":     spawnindex.CmdSpawn,
		"tile":      spawnindex.CmdTile,
		"council":   CmdCouncil,
		"model":     onDaemon(control.CmdModel),
		"models":    verbs.CmdModels,
		"wait":      lifecycle.CmdWait,
		"dispatch":  onDaemon(control.CmdDispatch),
		"reload":    lifecycle.CmdReload,
		"reset":     onDaemon(lifecycle.CmdNew),
		"new":       onDaemon(lifecycle.CmdNew),
		"restart":   lifecycle.CmdRestart,
		"rename":    lifecycle.CmdRename,
		"close":     closer,
		"kill":      closer,
		"detach":    commands.CmdDetach,
		"adopt":     commands.CmdAdopt,
		"reap":      reap,
		"abort":     closecmd.CmdAbort,
		"keys":      verbs.CmdKeys,
		"peek":      verbs.CmdPeek,
		"attach":    onDaemon(commands.CmdAttach),
		"tab":       verbs.CmdTab,
		"focus":     verbs.CmdFocus,
		"zoom":      verbs.CmdZoom,
		"move":      verbs.CmdMove,
		"space":     verbs.CmdSpace,
		"host":      onDaemon(verbs.CmdHost),
		"clean":     onDaemon(commands.CmdClean),
		"grant":     grant,
		"lock":      lock,
		"settings":  settingsHandler,
		"setup":     setupHandler,
		"--version": printVersion(version),
		"-V":        printVersion(version),
		"version":   printVersion(version),
		"help":      printUsage,
		"-h":        printUsage,
		"--help":    printUsage,
	}
}

// Deps is everything RunCommand reads from the machine.
type Deps struct {
	Getenv func(string) string
	Cwd    string
	// Files holds the help documents under help/.
	Files fs.FS
	// StdinIsTTY is whether stdin is a terminal.
	StdinIsTTY bool
	// Prompter asks the person the questions setup and reap put to them.
	Prompter setup.Prompter
}

// RunCommand runs one command line as the caller and reports its failure. It returns when the command has finished.
func RunCommand(ctx context.Context, deps Deps, argv []string) {
	var cmd *string
	rest := []string{}
	if len(argv) > 0 {
		cmd = &argv[0]
		rest = argv[1:]
	}
	// Help must never require setup, a daemon, or a current install to read.
	if topic := requestedHelpTopic(deps.Files, cmd, rest); topic != nil {
		commands.WriteStdout(*topic)
		return
	}
	// No logger exists before the orch dir is known, so a bad ORCH_DIR is printed and nothing else.
	orchDir, err := orchdir.EnvOrchDir(deps.Getenv)
	if err != nil {
		commands.WriteStdout(util.ErrorMessage(err) + "\n")
		commands.ExitCode = orchd.ExitCodeFailure
		return
	}
	installed := settings.FileSettingsManager(orchDir)
	created, err := services.CreateServices(services.ServicesOptions{
		OrchDir:  &orchDir,
		Settings: settings.ProjectViewSettingsManager(util.ProjectRoot(deps.Getenv, deps.Cwd), installed),
	})
	if err != nil {
		commands.WriteStdout(util.ErrorMessage(err) + "\n")
		commands.ExitCode = orchd.ExitCodeFailure
		return
	}
	manifest, err := util.PackageManifestAt()
	if err != nil {
		reportCommandFailure(created.Logger, err)
		return
	}
	version := manifest.Version
	directory := created.OrchDir
	// The setup gate never surfaces a raw config error. Either it routes into the wizard, or it
	// prints exactly what is missing and the command that fixes it. A refusal ends the run, so
	// the dispatch below is only ever reached with a real recorded configuration.
	needsSetup, err := NeedsFirstRunSetup(created.Settings.CurrentOrNull, cmd, deps.StdinIsTTY)
	if err != nil {
		reportCommandFailure(created.Logger, err)
		return
	}
	if needsSetup {
		runner := func(next []string) { RunCommand(ctx, deps, next) }
		if err := RunFirstTimeSetup(ctx, created, argv, runner, deps.Prompter, deps.StdinIsTTY); err != nil {
			reportCommandFailure(created.Logger, err)
		}
		return
	}
	// Nothing recorded and no TTY to walk the wizard on: say exactly what to run, rather than
	// letting an unconfigured command surface a config error deeper in.
	if !exemptFromSetupGate(cmd) {
		current, err := created.Settings.CurrentOrNull()
		if err != nil {
			reportCommandFailure(created.Logger, err)
			return
		}
		if composition.CompositionUnrecorded(current) {
			reportCommandFailure(created.Logger, commands.Die(SetupRequiredMessage(directory)))
			return
		}
	}
	entrypoint, err := client.DaemonEntrypoint(deps.Getenv)
	if err != nil {
		reportCommandFailure(created.Logger, err)
		return
	}
	sanitized, err := preflightSkew(directory, argv, entrypoint)
	if err != nil {
		reportCommandFailure(created.Logger, err)
		return
	}
	rest = sanitized[min(1, len(sanitized)):]
	if cmd == nil {
		if err := status.CmdStatusVerb(ctx, created, argv); err != nil {
			reportCommandFailure(created.Logger, err)
		}
		return
	}
	if handler, ok := CommandHandlers(version, deps.Prompter, deps.StdinIsTTY)[*cmd]; ok {
		if err := runAsCaller(ctx, created, *cmd, handler, rest); err != nil {
			reportCommandFailure(created.Logger, err)
		}
		return
	}
	if strings.HasPrefix(*cmd, "--") {
		if err := status.CmdStatusVerb(ctx, created, argv); err != nil {
			reportCommandFailure(created.Logger, err)
		}
		return
	}
	created.Logger.Error("command.unknown", orchlog.Fields(map[string]any{"command": *cmd}), nil)
	commands.WriteStdout("Unknown command: " + *cmd + "\n\n")
	usage()
	commands.ExitCode = orchd.ExitCodeFailure
}
