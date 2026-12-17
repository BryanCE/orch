// Package index is the CLI's front door: it picks a command's handler and runs it as the caller.
package index

import (
	"context"
	"errors"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"io/fs"
	"os"
	"os/exec"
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
	"github.com/BryanCE/orch/packages/orch-go/internal/machine"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchdir"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/services"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func usage(out *output.Output) error {
	catalogue, err := orchd.CLI()
	if err != nil {
		return err
	}
	out.Print(cli.RenderMap(catalogue.Commands))
	return nil
}

// helpTopic is one command's help from its spec and its `help/<name>.md`, or nil for a word no command owns.
func helpTopic(files fs.FS, word string) (*string, error) {
	spec, err := commands.CommandSpec(word)
	if err != nil || spec == nil {
		return nil, err
	}
	catalogue, err := orchd.CLI()
	if err != nil {
		return nil, err
	}
	topic := cli.RenderTopic(*spec, cli.ReadHelpDoc(files, spec.Name), catalogue.GlobalFlags)
	return &topic, nil
}

// isStaleGuardCommand says whether a command changes state, so a stale installed CLI must not run it.
func isStaleGuardCommand(cmd string) bool {
	switch cmd {
	case "spawn", "dispatch", "close", "kill", "reset", "new", "reload", "restart",
		"queue", "work", "model", "message", "detach", "adopt", "reap", "space":
		return true
	}
	return false
}

// isRegistrationExempt says whether a command never dials orchd, plus `status`, which registers itself.
func isRegistrationExempt(cmd string) bool {
	switch cmd {
	case "setup", "doctor", "settings", "daemon", "logs", "models", "status", "host",
		"help", "-h", "--help", "version", "-V", "--version":
		return true
	}
	return false
}

// runAsCaller records every other command's caller first: a raw terminal gets a row like any session.
func runAsCaller(ctx context.Context, out *output.Output, services types.Services, cmd string, handler handler, args []string) error {
	if !isRegistrationExempt(cmd) {
		if err := commands.RegisterCaller(ctx, out, commands.DaemonClientOf(services)); err != nil {
			return err
		}
	}
	return handler(ctx, out, services, args)
}

// preflightSkew refuses writes sent to a live daemon from a stale installed CLI.
func preflightSkew(ctx context.Context, directory types.OrchDir, argv []string) ([]string, error) {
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
		mutates = isStaleGuardCommand(cmd)
	}
	if !mutates || staleOk {
		return sanitized, nil
	}
	code, err := client.ReadDaemonCode(ctx, directory)
	if err != nil {
		return nil, err
	}
	if code.State() == client.DaemonCodeStale {
		return nil, refusal.Die("Refusing orch " + cmd + ": daemon hash=" + code.Running() + " differs from installed hash=" + code.Disk() + "; fix: orch daemon reload; override: --stale-ok")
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

// needsFirstRunSetup is true on a clean slate: no selections recorded yet, a TTY to prompt on, and a command that needs them.
// Settings are read only past the exemption: an exempt command is how a person mends a file that
// will not load, so reading it first would refuse them with the very error they came to fix.
func needsFirstRunSetup(settingsOf func() (*types.OrchSettings, error), cmd *string, stdinIsTTY bool) (bool, error) {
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
func requestedHelpTopic(files fs.FS, cmd *string, rest []string) (*string, error) {
	if cmd == nil {
		return nil, nil
	}
	if len(rest) > 0 && (rest[0] == "-h" || rest[0] == "--help") {
		return helpTopic(files, *cmd)
	}
	if *cmd == "help" && len(rest) > 0 {
		return helpTopic(files, rest[0])
	}
	return nil, nil
}

// handler runs one command.
type handler func(ctx context.Context, out *output.Output, services types.Services, args []string) error

// reportCommandFailure is the CLI boundary: it reports a failure and sets the process's exit code.
//
// The exit code is set rather than exiting so buffered stdout still
// flushes and no work is severed mid-write; the process ends on its own once the
// command unwinds. Every failure is logged here before it is rendered; refusals
// and unexpected failures follow the same boundary behavior.
func reportCommandFailure(logger types.Logger, out *output.Output, err error) int {
	var status commands.ExitStatus
	if errors.As(err, &status) {
		return int(status)
	}
	logger.Error("command.failed", orchlog.Text("error", err.Error()))
	out.Print(err.Error() + "\n")
	return orchd.ExitCodeFailure
}

func printVersion(version string) handler {
	return func(_ context.Context, out *output.Output, _ types.Services, _ []string) error {
		out.Print("orch " + version + "\n")
		return nil
	}
}

func printUsage(_ context.Context, out *output.Output, _ types.Services, _ []string) error {
	return usage(out)
}

// onDaemon runs a command that needs only what reaches orchd.
func onDaemon(handler func(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error) handler {
	return func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return handler(ctx, out, commands.DaemonClientOf(services), args)
	}
}

// commandHandlers is the handler of every command word. The prompter answers the commands that ask the person a question.
func commandHandlers(out *output.Output, reg *settings.Registry, version string, prompter setup.Prompter, stdinIsTTY bool) map[string]handler {
	closer := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return closecmd.CmdClose(ctx, out, services, args)
	}
	reap := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return commands.CmdReap(ctx, out, services, args, prompter)
	}
	grant := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return commands.CmdGrant(ctx, out, services, args, commands.GrantTerminalOn(out, os.Stdin))
	}
	lock := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		code, err := commands.CmdLock(ctx, out, services, args, commands.ShellOn(exec.CommandContext, services.Getenv, services.Environ))
		if err != nil {
			return err
		}
		if code != orchd.ExitCodeSuccess {
			return commands.ExitStatus(code)
		}
		return nil
	}
	settingsHandler := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return verbs.CmdSettings(ctx, out, reg, services, args, run.Exec, prompter)
	}
	setupHandler := func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
		return cmdSetup(ctx, out, reg, services, args, prompter, stdinIsTTY)
	}
	return map[string]handler{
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
		"doctor": onDaemon(func(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
			return commands.CmdDoctor(ctx, out, services, args, prompter)
		}),
		"update": commands.CmdUpdate,
		"work":   commands.CmdWork,
		"review": func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
			return cmdReview(ctx, out, services, args)
		},
		"result":  verbs.CmdResult,
		"message": onDaemon(control.CmdMessage),
		"orchs":   commands.CmdOrchs,
		"pipe":    onDaemon(control.CmdPipe),
		"tail":    verbs.CmdTail,
		"session": verbs.CmdSession,
		"pane":    verbs.CmdPane,
		"spawn":   spawnindex.CmdSpawn,
		"tile":    spawnindex.CmdTile,
		"council": func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
			return cmdCouncil(ctx, out, reg, services, args)
		},
		"model":    onDaemon(control.CmdModel),
		"models":   verbs.CmdModels,
		"wait":     lifecycle.CmdWait,
		"dispatch": onDaemon(control.CmdDispatch),
		"reload":   lifecycle.CmdReload,
		"reset":    onDaemon(lifecycle.CmdNew),
		"new":      onDaemon(lifecycle.CmdNew),
		"restart":  lifecycle.CmdRestart,
		"rename":   lifecycle.CmdRename,
		"close":    closer,
		"kill":     closer,
		"detach":   commands.CmdDetach,
		"adopt":    commands.CmdAdopt,
		"reap":     reap,
		"abort":    closecmd.CmdAbort,
		"keys":     verbs.CmdKeys,
		"peek":     verbs.CmdPeek,
		"attach":   onDaemon(commands.CmdAttach),
		"tab":      verbs.CmdTab,
		"focus":    verbs.CmdFocus,
		"zoom":     verbs.CmdZoom,
		"move":     verbs.CmdMove,
		"space":    verbs.CmdSpace,
		"host": func(ctx context.Context, out *output.Output, services types.Services, args []string) error {
			return verbs.CmdHost(ctx, out, reg, services, args, prompter)
		},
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

// CommandLine is the orch command line program over one machine: its environment, the directory it was
// started in, its help documents, its terminal and the person at it.
type CommandLine struct {
	Machine machine.Facts
	Cwd     string
	// Files holds the help documents under help/.
	Files fs.FS
	// StdinIsTTY is whether stdin is a terminal.
	StdinIsTTY bool
	// Prompter asks the person the questions setup and reap put to them.
	Prompter setup.Prompter
	Stdout   *output.Output
}

// reportStartupFailure prints a failure that came before a logger existed, and sets the exit code.
func reportStartupFailure(err error, out *output.Output) int {
	out.Print(err.Error() + "\n")
	return orchd.ExitCodeFailure
}

// answerHelpRequest prints the help topic a help request names, and says whether that ended the run.
func (c CommandLine) answerHelpRequest(cmd *string, rest []string) (bool, int) {
	topic, err := requestedHelpTopic(c.Files, cmd, rest)
	if err != nil {
		return true, reportStartupFailure(err, c.Stdout)
	}
	if topic == nil {
		return false, orchd.ExitCodeSuccess
	}
	c.Stdout.Print(*topic)
	return true, orchd.ExitCodeSuccess
}

// handleSetupGate routes a command with nothing recorded into first-time setup, or refuses it. It says whether the run ended here.
func (c CommandLine) handleSetupGate(ctx context.Context, reg *settings.Registry, created types.Services, argv []string, cmd *string) (bool, int) {
	// The setup gate never surfaces a raw config error. Either it routes into the wizard, or it
	// prints exactly what is missing and the command that fixes it. A refusal ends the run, so
	// the dispatch is only ever reached with a real recorded configuration.
	needsSetup, err := needsFirstRunSetup(created.Settings.CurrentOrNull, cmd, c.StdinIsTTY)
	if err != nil {
		return true, reportCommandFailure(created.Logger, c.Stdout, err)
	}
	if needsSetup {
		runner := func(next []string) int { return c.Run(ctx, next) }
		if err := runFirstTimeSetup(ctx, c.Stdout, reg, created, argv, runner, c.Prompter, c.StdinIsTTY); err != nil {
			return true, reportCommandFailure(created.Logger, c.Stdout, err)
		}
		return true, orchd.ExitCodeSuccess
	}
	// Nothing recorded and no TTY to walk the wizard on: say exactly what to run, rather than
	// letting an unconfigured command surface a config error deeper in.
	if exemptFromSetupGate(cmd) {
		return false, orchd.ExitCodeSuccess
	}
	current, err := created.Settings.CurrentOrNull()
	if err != nil {
		return true, reportCommandFailure(created.Logger, c.Stdout, err)
	}
	if composition.CompositionUnrecorded(current) {
		return true, reportCommandFailure(created.Logger, c.Stdout, refusal.Die(setupRequiredMessage(created.OrchDir)))
	}
	return false, orchd.ExitCodeSuccess
}

// dispatchCommand runs the handler of the command word. With no word, or a flag word, it runs the status verb; an unknown word is reported.
func (c CommandLine) dispatchCommand(ctx context.Context, reg *settings.Registry, version string, created types.Services, cmd *string, argv, rest []string) int {
	if cmd == nil {
		if err := status.CmdStatusVerb(ctx, c.Stdout, created, argv); err != nil {
			return reportCommandFailure(created.Logger, c.Stdout, err)
		}
		return orchd.ExitCodeSuccess
	}
	if command, ok := commandHandlers(c.Stdout, reg, version, c.Prompter, c.StdinIsTTY)[*cmd]; ok {
		if err := runAsCaller(ctx, c.Stdout, created, *cmd, command, rest); err != nil {
			return reportCommandFailure(created.Logger, c.Stdout, err)
		}
		return orchd.ExitCodeSuccess
	}
	if strings.HasPrefix(*cmd, "--") {
		if err := status.CmdStatusVerb(ctx, c.Stdout, created, argv); err != nil {
			return reportCommandFailure(created.Logger, c.Stdout, err)
		}
		return orchd.ExitCodeSuccess
	}
	created.Logger.Error("command.unknown", orchlog.Text("command", *cmd))
	c.Stdout.Print("Unknown command: " + *cmd + "\n\n")
	if err := usage(c.Stdout); err != nil {
		return reportCommandFailure(created.Logger, c.Stdout, err)
	}
	return orchd.ExitCodeFailure
}

// Run runs one command line as the caller and reports its failure. It returns when the command has finished.
func (c CommandLine) Run(ctx context.Context, argv []string) int {
	var cmd *string
	rest := []string{}
	if len(argv) > 0 {
		cmd = &argv[0]
		rest = argv[1:]
	}
	// Help must never require setup, a daemon, or a current install to read.
	if handled, code := c.answerHelpRequest(cmd, rest); handled {
		return code
	}
	// No logger exists before the orch dir is known, so a bad ORCH_DIR is printed and nothing else.
	orchDir, err := orchdir.EnvOrchDir(c.Machine.Getenv)
	if err != nil {
		return reportStartupFailure(err, c.Stdout)
	}
	reg, err := settings.LoadRegistry()
	if err != nil {
		return reportStartupFailure(err, c.Stdout)
	}
	installed := settings.FileSettingsManager(reg, orchDir)
	created, err := services.CreateServices(reg, c.Machine, services.ServicesOptions{
		OrchDir:  orchd.Some(orchDir),
		Settings: settings.ProjectViewSettingsManager(reg, util.ProjectRoot(c.Machine.Getenv, c.Cwd), installed),
	})
	if err != nil {
		return reportStartupFailure(err, c.Stdout)
	}
	manifest, err := util.PackageManifestAt()
	if err != nil {
		return reportCommandFailure(created.Logger, c.Stdout, err)
	}
	if done, code := c.handleSetupGate(ctx, reg, created, argv, cmd); done {
		return code
	}
	sanitized, err := preflightSkew(ctx, created.OrchDir, argv)
	if err != nil {
		return reportCommandFailure(created.Logger, c.Stdout, err)
	}
	rest = sanitized[min(1, len(sanitized)):]
	return c.dispatchCommand(ctx, reg, manifest.Version, created, cmd, argv, rest)
}
