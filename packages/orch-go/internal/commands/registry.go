// Every orch command, declared once. The parser reads the flags; `orch help` and every usage line read all of it.
package commands

import (
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func textPtr(value string) *string { return &value }

// flag declares one flag. An empty placeholder is none.
func flag(name string, arity orchd.FlagArity, placeholder, help string) orchd.FlagSpec {
	spec := orchd.FlagSpec{Name: name, Arity: arity, Help: help}
	if placeholder != "" {
		spec.Placeholder = textPtr(placeholder)
	}
	return spec
}

// aliasedFlag declares one flag with other spellings.
func aliasedFlag(name string, aliases []string, arity orchd.FlagArity, placeholder, help string) orchd.FlagSpec {
	spec := flag(name, arity, placeholder, help)
	spec.Aliases = &aliases
	return spec
}

// helped is the flag with another help line.
func helped(spec orchd.FlagSpec, help string) orchd.FlagSpec {
	spec.Help = help
	return spec
}

// holding is the flag with another placeholder.
func holding(spec orchd.FlagSpec, placeholder string) orchd.FlagSpec {
	spec.Placeholder = textPtr(placeholder)
	return spec
}

// taking is the flag with another arity.
func taking(spec orchd.FlagSpec, arity orchd.FlagArity) orchd.FlagSpec {
	spec.Arity = arity
	return spec
}

func flagList(flags ...orchd.FlagSpec) []orchd.FlagSpec {
	return append([]orchd.FlagSpec{}, flags...)
}

// command declares one command or subcommand. An empty args is none.
func command(name, args, summary string, flags []orchd.FlagSpec, subcommands ...orchd.CommandSpec) orchd.CommandSpec {
	spec := orchd.CommandSpec{Name: name, Summary: summary, Flags: &flags}
	if args != "" {
		spec.Args = textPtr(args)
	}
	if len(subcommands) > 0 {
		spec.Subcommands = &subcommands
	}
	return spec
}

func aliased(spec orchd.CommandSpec, aliases ...string) orchd.CommandSpec {
	spec.Aliases = &aliases
	return spec
}

func openFlagged(spec orchd.CommandSpec) orchd.CommandSpec {
	open := orchd.CommandSpecOpenFlagsTrue
	spec.OpenFlags = &open
	return spec
}

func inSection(section orchd.HelpSection, specs ...orchd.CommandSpec) []orchd.CommandSpec {
	out := make([]orchd.CommandSpec, len(specs))
	for i, spec := range specs {
		spec.Section = &section
		out[i] = spec
	}
	return out
}

func joinIds[Id ~string](ids []Id) string {
	words := make([]string, len(ids))
	for i, id := range ids {
		words[i] = string(id)
	}
	return strings.Join(words, ", ")
}

func adapterIdList() string { return joinIds(types.ADAPTER_IDS[:]) }
func backendIdList() string { return joinIds(types.BACKEND_IDS[:]) }
func formIdList() string    { return joinIds(types.FormIds[:]) }

func formIdChoices() string {
	words := make([]string, len(types.FormIds))
	for i, id := range types.FormIds {
		words[i] = string(id)
	}
	return strings.Join(words, "|")
}

var flagAll = flag("--all", orchd.FlagArityNone, "", "Every agent you may act on, instead of named targets.")
var flagSteal = flag("--steal", orchd.FlagArityNone, "", "Act on an agent a live foreign holder leases.")
var flagStealLease = helped(flagSteal, "Operator-only. Take the lease from a live holder.")
var flagEndsHeld = aliasedFlag("--yes", []string{"-y"}, orchd.FlagArityNone, "", "Go ahead even though it ends every agent whose PTY orchd holds.")
var flagSpace = flag("--space", orchd.FlagArityOne, "<space>", "Only that orch space.")
var flagReachSpace = helped(flagSpace, "Resolve the target in that space. Operator-only outside your own.")
var flagsDrive = flagList(flagStealLease, flagReachSpace)
var flagRaw = flag("--raw", orchd.FlagArityNone, "", "Send the exact prompt, with no worker header.")
var flagModel = flag("--model", orchd.FlagArityOne, "<model[:thinking]>", "Pin the model. A short name expands to the one listed, allowed model that contains it.")
var flagThinking = flag("--thinking", orchd.FlagArityOne, "<level>", "Thinking effort: off, minimal, low, medium, high, xhigh, max.")
var flagHarness = flag("--harness", orchd.FlagArityOne, "<harness>", "Harness id: "+adapterIdList()+".")
var flagPromptLocal = flag("--local", orchd.FlagArityNone, "", "Act on this project's entries, beside its settings file, which win over the global ones here.")
var flagSettingsHost = flag("--host", orchd.FlagArityOne, "<host>", "Read and write that linked host's global settings from here, as you do this machine's. orch host list names the hosts.")
var flagPlexer = flag("--plexer", orchd.FlagArityOne, "<plexer>", "Plexer id: "+backendIdList()+".")
var flagDir = flag("--dir", orchd.FlagArityOne, "<path>", "Directory the agent starts in. Default: the spawner's own.")
var flagCouncilDir = flag("--dir", orchd.FlagArityOne, "<path>", "Directory the council was convened from. Default: this one.")
var flagCount = flag("-n", orchd.FlagArityOne, "<count>", "How many.")
var flagOnly = flag("--only", orchd.FlagArityOne, "<state,...>", "Keep only rows in these states.")
var flagHide = flag("--hide", orchd.FlagArityOne, "<state,...>", "Drop rows in these states.")

var streamFlags = flagList(
	flag("--agent", orchd.FlagArityMany, "<target>", "Watch one agent. Repeatable."),
	helped(flagAll, "Operator-only. Also the other orchs' agents in your space. Never past it."),
	flagOnly,
	flagHide,
	flag("--since-seq", orchd.FlagArityOne, "<seq>", "Resume after this sequence in the current event log; a replaced or pruned log starts at its current place."),
	flag("--once", orchd.FlagArityNone, "", "Print what is buffered and exit instead of streaming."),
)

// GlobalFlags are accepted on every command.
var GlobalFlags = flagList(
	aliasedFlag("--help", []string{"-h"}, orchd.FlagArityNone, "", "Print this command's help."),
	flag("--json", orchd.FlagArityNone, "", "Machine-readable output."),
	flag("--stale-ok", orchd.FlagArityNone, "", "Run against a daemon whose code hash differs from the installed build."),
)

var commandTerm = policy.Term("orch")

var observeCommands = inSection(orchd.HelpSectionObserve,
	command("status", "", "Fleet table with cost and context. The default command.", flagList(
		flag("--capacity", orchd.FlagArityNone, "", "Print only the capacity line."),
		flag("--human", orchd.FlagArityNone, "", "Render harness and directory details for a person."),
		helped(flagAll, "Operator-only. Also the other orchs' agents in your space, and panes orch did not spawn."),
		helped(flagSpace, "Read one named space."),
		flag("--agent", orchd.FlagArityOne, "<target>", "Show one agent, whatever its state."),
		flagOnly,
		helped(holding(flagHide, "<column|state,...>"), "Drop these columns, and rows in these states."),
		flag("--live", orchd.FlagArityNone, "", "Full-screen table redrawn on every daemon event. TTY only; q or esc quits."),
	)),
	command("whoami", "", "Who orch sees as the caller in this terminal.", flagList()),
	command("orchs", "", fmt.Sprintf("The live leading %ss you are paired with, and the project each works in. The human sees every one.", commandTerm), flagList(),
		command("pair", "<orch> <orch>", fmt.Sprintf("Let two leading %ss list and message each other. The human runs it.", commandTerm), flagList()),
		command("unpair", "<orch> <orch>", fmt.Sprintf("End the pair of two leading %ss. The human runs it.", commandTerm), flagList()),
	),
	command("monitor", "", "Push stream of the states an orch acts on. Arm it as a Monitor, one per caller.", streamFlags),
	command("events", "", "Every state transition, mid-turn flips included.", streamFlags),
	command("questions", "", "Agents blocked on a question.", flagList(helped(flagAll, "Operator-only. Every agent on the machine."))),
	command("runs", "[<target>]", "Dispatch history, newest first.", flagList(helped(flagCount, "How many rows."))),
	command("logs", "", "Structured diagnosis records. --json emits raw records.", flagList(
		flag("--since", orchd.FlagArityOne, "<duration>", "Records from then on: "+cli.DURATION_FORMS+". Milliseconds count from the epoch."),
		flag("--level", orchd.FlagArityOne, "<level>", "Exact severity to include."),
		flag("--agent", orchd.FlagArityOne, "<target>", "Only that agent's records."),
		flag("--dispatch", orchd.FlagArityOne, "<id>", "Only that dispatch's records."),
	)),
)

var dispatchCommands = inSection(orchd.HelpSectionDispatch,
	command("dispatch", `<target> "<prompt>" | --file <path>|-`, "Send a task onto a clean session. Durable.", append(flagList(
		flag("--file", orchd.FlagArityOne, "<path>|-", "Read the prompt from a file, or from stdin with '-'."),
		flag("--with", orchd.FlagArityMany, "<path>", "A file or directory the agent opens for context. Must exist."),
		flag("--keep-context", orchd.FlagArityNone, "", "Send onto the session the agent already has, without clearing it."),
		flag("--rename", orchd.FlagArityOne, "<name>", "Rename the agent before sending the task."),
		flagRaw,
		flagModel,
		flagThinking,
		helped(flagHarness, "Route through this harness instead of the recorded one."),
	), flagsDrive...)),
	command("message", "<target>[,<target>...] <text...> | --all <text...>", fmt.Sprintf("Put text in front of an agent: your worker, your lead, or a paired %s.", commandTerm),
		append(flagList(helped(flagAll, "Operator-only. Every live agent you hold.")), flagsDrive...),
		command("read", "<code>", "The full text of a message sent to or by you, by the code its monitor line names.", flagList()),
	),
	command("pipe", `<target> <target> ["<instruction>"]`, "Hand the first agent's result to the second.", flagList()),
	command("model", "<target> <model[:thinking]>", "Change the model.",
		append(flagList(flag("--no-wait", orchd.FlagArityNone, "", "Return before the agent confirms the change.")), flagsDrive...)),
	command("wait", "<target>", "Block until one agent reaches a state.", flagList(
		flag("--status", orchd.FlagArityOne, "<state>", "The state to wait for: done, idle, working, blocked. Default done."),
		flag("--timeout", orchd.FlagArityOne, "<duration>", "Give up after this long: "+cli.DURATION_FORMS+". A date/time gives up at that instant."),
	)),
)

var collectCommands = inSection(orchd.HelpSectionCollect,
	command("result", "<target>...", "Each target's result. --json prints one array, one entry per target.", flagList(helped(flagSteal, "Read an agent a live foreign holder leases."))),
	command("tail", "<target>", "Last session entries.", flagList(helped(flagCount, "How many entries. Default: the counts.tail setting."))),
	command("peek", "<target>", "What is on the pane screen now.", flagList(helped(flagCount, "How many screen lines. Default: the counts.peek setting."))),
	command("attach", "<target>", "Watch and type into an agent's live screen, wherever it runs. The detach key leaves it running.", flagList()),
	command("session", "<target>", "Session path and stats.", flagList()),
)

var flagTaker = flag("--agent", orchd.FlagArityOne, "<target>", "The agent that takes it. Default: the caller.")
var flagLane = flag("--lane", orchd.FlagArityOne, "<lane>", "Only an agent spawned into this lane takes it. Default: only an agent in no lane.")

// taskFlags say where a task is filed and who may take it: `queue add` and `queue load` take the same.
var taskFlags = flagList(
	flag("--agent", orchd.FlagArityOne, "<target>", "Scope the task to one agent."),
	flag("--pack", orchd.FlagArityOne, "<target>", "Scope the task to that agent's pack."),
	helped(flagSpace, "Scope the task to a space."),
	flagLane,
	helped(flagHarness, "Only an agent on this harness takes it."),
	helped(holding(flagModel, "<glob>"), "Only an agent whose model matches this glob (*haiku*) takes it."),
)

var queueCommands = inSection(orchd.HelpSectionQueue,
	command("queue", "", "Durable task queue.", flagList(),
		command("add", `"<task text>"`, "Add a task and print its id.", taskFlags),
		command("load", "<file>", "Add one task per '## ' section of a plan file, in file order. Text above the first section starts every task.", taskFlags),
		command("list", "", "Queued, claimed, and settled tasks.", flagList()),
		command("history", "", "Completed, failed, and cancelled tasks.", flagList()),
		command("cancel", "<id>", "Cancel an unclaimed task.", flagList()),
		command("edit", `<id> "<task text>"`, "Replace an unclaimed task's text.", flagList()),
		command("take-on", "<id>", "Claim a task for an agent now.", flagList(flagTaker)),
		command("reap", "<id>", "Delete a settled task.", flagList()),
		command("intake", "[<space>]", "Pull queued tasks into an agent.", flagList(
			flag("--close", orchd.FlagArityNone, "", "Close the agent when the intake settles."),
			helped(flagTaker, "The agent that takes them. Default: the caller."),
		)),
	),
	command("work", "", "Assign queued tasks to idle agents.", flagList(flag("--pass", orchd.FlagArityNone, "", "One assignment pass instead of the daemon's loop."))),
)

var reviewCommands = inSection(orchd.HelpSectionReview,
	command("review", "", "Review finished worktree agents.", flagList(),
		command("list", "", "Finished worktree agents with commits ahead of their base.", flagList()),
		command("approve", "<target>", "Land the branch on its base, close the agent, remove the worktree.", flagList()),
		command("reject", `<target> -m "<feedback>"`, "Re-dispatch feedback into the same worktree.", flagList(flag("-m", orchd.FlagArityOne, "<feedback>", "The feedback to send."))),
	),
)

var flagWorktree = flag("--worktree", orchd.FlagArityNone, "", "A git worktree per agent, forked from the branch checked out here.")
var flagWorktreeProvider = flag("--worktree-provider", orchd.FlagArityOne, "<git|worktrunk>", "The tool that makes it. Implies --worktree. Default: the worktrees.provider setting.")
var flagTabSteal = helped(flagSteal, "Act on a tab holding an agent a live foreign holder leases.")

var agentCommands = inSection(orchd.HelpSectionAgents,
	command("spawn", "<name>...", "One fleet, one command. The names are the agents.", flagList(
		flag("--tab", orchd.FlagArityOne, "<tab>", "The tab label. Default: a random label like elk-glacier-01."),
		helped(taking(flagModel, orchd.FlagArityMany), "The model. One, or one per name."),
		flagDir, flagThinking,
		flag("--host", orchd.FlagArityOne, "<host>", "Run the agents on this host from settings.hosts, in --dir there; inside a plexer a pane here shows each one."),
		helped(taking(flagHarness, orchd.FlagArityMany), "Harness id: "+adapterIdList()+". One, or one per name."),
		flag("--form", orchd.FlagArityOne, "<"+formIdChoices()+">", "Form for every name: "+formIdList()+"."),
		flagPlexer,
		helped(flagSpace, "The orch space the agents join."),
		flag("--prompt", orchd.FlagArityMany, "<text>", "The task text. One, or one per name."),
		flag("--file", orchd.FlagArityMany, "<path>|-", "The task file. One, or one per name. '-' reads stdin."),
		flag("--with", orchd.FlagArityMany, "[<name>=]<path>", "A context file or directory. Must exist."),
		flag("--tasks", orchd.FlagArityOne, "<path>", "A JSON array of task strings, one per name."),
		flag("--read-only", orchd.FlagArityNone, "", "Every agent keeps only the tools that read: no shell, no MCP tool, no extension tool."),
		flag("--out", orchd.FlagArityMany, "<dir>", "With --read-only: the one directory an agent may write in. One, or one per name."),
		helped(flagLane, "The queue lane every agent drains: it takes only tasks filed under that lane."),
		flagWorktree, flagWorktreeProvider,
	)),
	command("tile", "<tab> <name>", "Add one named agent to an existing tab.", flagList(flagModel, flagDir, flagThinking, flagHarness, flagPlexer, flagWorktree, flagWorktreeProvider)),
	command("council", "", "Agents on different models review one subject and score it, round by round.", flagList(),
		command("convene", "<council> [<member>...]", "Launch the members read-only and send them round 1. Names no member: the council.models lineup.", flagList(
			flag("--prompt", orchd.FlagArityOne, "<text>", "What the members review, and what a good one looks like."),
			flag("--with", orchd.FlagArityMany, "<path>", "A file or directory the members read. Must exist."),
			helped(taking(flagModel, orchd.FlagArityMany), "The model of the members you name. One, or one per member."),
			helped(taking(flagHarness, orchd.FlagArityMany), "Harness of the members you name: "+adapterIdList()+". One, or one per member."),
			flagThinking,
			helped(flagDir, "Directory the council is convened from, and its members start in. Default: this one."),
			flag("--form", orchd.FlagArityOne, "<"+formIdChoices()+">", "Form for every member: "+formIdList()+"."),
			flagPlexer,
			helped(flagSpace, "The orch space the members join."),
			flag("--tab", orchd.FlagArityOne, "<tab>", "The members' tab. Default: the council's name."),
		)),
		command("round", "<council> <text...>", "Send the next round onto each member's conversation. The text says what changed.", flagList(
			flag("--with", orchd.FlagArityMany, "<path>", "A file or directory the members read. Must exist."),
			flagCouncilDir,
		)),
		command("message", "<council> <text...>", "Message every member still writing the current round, mid-round. A ruling the members must hold to.", flagList(flagCouncilDir)),
		command("scores", "<council>", "Each member's score for each round, with what its runs cost.", flagList(flagCouncilDir)),
		command("close", "<council>", "Close the council and every member still running.", flagList(flagCouncilDir)),
	),
	command("rename", "<target> <name>", "Set the agent name. --pane sets the border label.", flagList(
		flag("--pane", orchd.FlagArityNone, "", "Set only the pane border label and leave the agent name alone."),
		flagSteal,
	)),
	aliased(command("reset", "<target>... | --all", "Fresh session, same agent (alias: new).", flagList(flagAll, flagModel, flagThinking, flagSteal)), "new"),
	command("reload", "<target>... | --all", "Live-reload code after a rebuild.", flagList(flagAll, flagSteal)),
	command("restart", "<target>... | --all", "Relaunch the harness process.", flagList(
		flagAll,
		helped(flagHarness, "Relaunch on this harness. Default: the recorded one."),
		helped(flagModel, "Model for the relaunch. Required when --harness changes the harness."),
		flag("--form", orchd.FlagArityOne, "<tui|acp|server>", "Relaunch in this form, resuming the recorded session. Default: the agent's current form."),
		flagSteal,
	)),
	aliased(command("close", "<target>... | --all", "Close (alias: kill).", flagList(
		helped(flagAll, "Your own tree: every agent you spawned or adopted, at any depth. Never you."),
		flag("--stream", orchd.FlagArityNone, "", "Also kill your 'orch monitor' or 'orch events' stream."),
	)), "kill"),
	command("abort", "<target> [<text...>]", "Cancel the current turn, then message the text.", flagList()),
	command("detach", "<target>", "Release the lease. The agent keeps running.", flagList(flagStealLease)),
	command("adopt", "[<target>...] | --all", "List orphans, or take the named ones.", flagList(helped(flagAll, "Every orphan."), flagStealLease)),
	command("reap", "[<target>]", "Delete an agent record.", flagList(flag("--dead", orchd.FlagArityNone, "", "Sweep every provably dead agent without asking."))),
	command("grant", "[<id>]", "Approve an action an agent was refused.", flagList(),
		command("list", "", "What is waiting for approval.", flagList()),
		command("test", "", "Check that your signer works: sign a request that approves nothing.", flagList()),
	),
	command("lock", "-- '<command>'", "Run a locked or gated command once orchd allows it.", flagList()),
	command("focus", "<target>", "Jump the user's view to that pane.", flagList(flagSteal)),
	command("zoom", "<target>", "Zoom the pane full-tab. Default: flip.", flagList(
		flag("--zoom", orchd.FlagArityNone, "", "Zoom in."),
		flag("--no-zoom", orchd.FlagArityNone, "", "Zoom out."),
		flagSteal,
	)),
	command("move", "<target> --tab <tab> | --new-tab", "Move a pane to another tab.", flagList(
		flag("--tab", orchd.FlagArityOne, "<tab>", "The tab to move into."),
		flag("--split", orchd.FlagArityOne, "<right|down>", "Where the pane lands in that tab."),
		flag("--new-tab", orchd.FlagArityNone, "", "Move into a fresh tab."),
		flag("--label", orchd.FlagArityOne, "<label>", "Label for the fresh tab."),
		flagSteal,
	)),
	command("keys", "<target> <key>...", "Send raw keys.", flagList(flagSteal)),
	command("pane", "", "Raw panes, for scripts.", flagList(),
		command("list", "", "List panes.", flagList(helped(flagAll, "Operator-only. Also panes orch did not spawn."))),
	),
)

var tabCommands = inSection(orchd.HelpSectionTabs,
	command("tab", "", "Tab management.", flagList(),
		command("list", "", "List tabs.", flagList(helped(flagAll, "Also tabs outside the plexer grouping your pane is in."))),
		command("new", "", "Create a tab. Prints the root pane id. Never steals focus.", flagList(
			flag("--label", orchd.FlagArityOne, "<label>", "The tab label."),
			helped(flagSpace, "The orch space to create it in."),
			helped(flagDir, "Directory the root pane starts in."),
		)),
		command("rename", "<tab> <label>", "Relabel a tab.", flagList(flagTabSteal)),
		command("close", "<tab>", "Close a tab.", flagList(flagTabSteal)),
		command("focus", "<tab>", "Jump the user's view to that tab.", flagList(flagTabSteal)),
	),
	command("space", "", "orch's own grouping of related work.", flagList(),
		command("list", "", "List spaces by name.", flagList()),
		command("create", "<name>", "Create a space, and its home where one can be held.", flagList()),
		command("rename", "<space> <name>", "Rename a space, and its home where it has one.", flagList()),
		command("delete", "<space>", "Delete an empty space, closing its home.", flagList()),
		command("focus", "<space>", "Focus a space's home.", flagList()),
	),
)

var maintenanceCommands = inSection(orchd.HelpSectionMaintenance,
	command("daemon", "", "The resident daemon (orchd).", flagList(),
		command("start", "", "Spawn orchd detached.", flagList(aliasedFlag("--fg", []string{"--foreground"}, orchd.FlagArityNone, "", "Keep it attached to this terminal."))),
		command("stop", "", "SIGTERM the daemon that holds this ORCH_DIR's lock. Ends every agent it holds.", flagList(flagEndsHeld)),
		command("status", "", "pid, uptime, code hash, transport, held agents, and subsystem health.", flagList()),
		command("reload", "", "Re-exec the daemon on the freshly installed code. Ends every agent it holds.", flagList(flagEndsHeld)),
	),
	command("host", "", "Other machines orch runs agents on, and the SSH link to each.", flagList(),
		command("list", "", "Each configured host, its link, and when it was last seen.", flagList()),
		command("add", "<host>", "Add a host: confirm its key, and get the line that lets orch in.", flagList(
			flag("--dest", orchd.FlagArityOne, "<user@host>", "Where ssh connects. The host may be an IP, a tailnet name, or any name DNS resolves."),
			flag("--port", orchd.FlagArityOne, "<port>", "ssh port, when not 22."),
			flag("--shell", orchd.FlagArityOne, "<posix|wsl|windows>", "Where orch runs there; on a Windows host, add asks when this is not given."),
		)),
		command("key", "<host>", "Print the authorized_keys line that lets orch into a host.", flagList()),
		command("check", "<host>", "Bring a host's link up and say which machine answered.", flagList()),
		command("forget", "<host>", "Forget which machine a host name meant, after that machine was replaced.", flagList()),
		command("serve", "", "The far end of a link. orchd runs it over ssh.", flagList(flag("--origin", orchd.FlagArityOne, "<host-id>", "The host whose orchd holds the link, pinned by the forced command."))),
	),
	command("doctor", "", "Check the install and fix it.", flagList(
		flag("--fix", orchd.FlagArityNone, "", "On a TTY, open the fix menu."),
		aliasedFlag("--yes", []string{"-y"}, orchd.FlagArityNone, "", "Apply every fix unattended. How CI and non-TTY repairs run."),
	)),
	command("update", "", "Install the newest orch on your release channel, then restart orchd on it. Ends every agent orchd holds.", flagList(
		flag("--check", orchd.FlagArityNone, "", "Only say whether a newer orch is out."),
		flagEndsHeld,
	)),
	command("clean", "", "Remove dead agent dirs and orphaned worktrees.", flagList(
		flag("--all", orchd.FlagArityNone, "", "Also delete every dead agent's records and history. With --worktrees, discard unmerged work."),
		flag("--worktrees", orchd.FlagArityNone, "", "Also remove orphaned worktrees that are empty or merged."),
	)),
	command("setup", "", "Onboarding wizard.", flagList(
		helped(holding(flagHarness, "<harness,...>"), "The harnesses to enable. The first is the default."),
		helped(holding(flagPlexer, "<plexer,...>"), "The plexers to enable. The first is the default."),
		helped(holding(taking(flagModel, orchd.FlagArityMany), "<harness>=<model[:thinking]>"), "Launch model per harness. A bare model applies only where that harness lists it."),
		flag("--runtime", orchd.FlagArityOne, "<runtime>", "The JS runtime orch runs under."),
		aliasedFlag("--yes", []string{"-y"}, orchd.FlagArityNone, "", "Never prompt. Missing dependencies are reported unless --install."),
		flag("--install", orchd.FlagArityNone, "", "Install every missing dependency without asking."),
		flag("--no-install", orchd.FlagArityNone, "", "Report what is missing without installing."),
		flag("--copy", orchd.FlagArityNone, "", "Copy shims instead of symlinking."),
		flag("--skills", orchd.FlagArityNone, "", "Install orch's packaged skills without asking."),
		flag("--no-skills", orchd.FlagArityNone, "", "Skip the skills without asking."),
		flag("--refresh", orchd.FlagArityNone, "", "Ask every harness for its models again instead of using the stored catalogues."),
		flag("--smoke", orchd.FlagArityNone, "", "Spawn one headless agent at the end to prove the install."),
	)),
	command("settings", "[<key> [<value>]]", "Every effective setting and its source.", flagList(
		helped(flagHarness, "Switch the default harness."),
		helped(flagPlexer, "Switch the default plexer."),
		flag("--local", orchd.FlagArityNone, "", "Act on this project's own file (the project.file setting names it), whose values override the global file here only. Without it, a write, a clear or an edit in the editor goes to the global file every project inherits. With no key, opens the same editor writing the local file, or off a terminal lists the local file's values."),
		flag("--clear", orchd.FlagArityNone, "", "Remove the key so it falls back: from the global file to the default, or with --local from the local file to the global value."),
		flagSettingsHost,
	),
		command("models", "", "Re-pick, per harness: launch model, picker quicklist, and the launchable set.", flagList(
			helped(flagHarness, "One harness instead of every enabled one."),
			holding(flagModel, "<harness>=<model[:thinking]>"),
			flag("--refresh", orchd.FlagArityNone, "", "Ask the harnesses again instead of using the stored catalogues."),
			flagSettingsHost,
		)),
		command("thinking", "[<level>]", "Thinking effort for every launch, independent of the model.", flagList(
			helped(flagHarness, "Set or clear that harness's override instead of the global default."),
			flag("--clear", orchd.FlagArityNone, "", "Remove the override named by --harness."),
			flagSettingsHost,
		)),
		command("skills", "", "Turn the skill install on or off and choose where it writes.", flagList(
			flag("--skills", orchd.FlagArityNone, "", "Write every packaged skill now."),
			flag("--no-skills", orchd.FlagArityNone, "", "Record the refusal and leave files already there alone."),
			flag("--store", orchd.FlagArityOne, "<path>", "The one directory holding the real files. Default ~/.agents/skills."),
			flag("--link", orchd.FlagArityOne, "<path>[,<path>...]", "Harness directories symlinked into the store. Default: the skills directory of each enabled harness that has its own."),
			flagSettingsHost,
		)),
		command("notify", "", "The sinks orchd delivers notifications through.", flagList(flagSettingsHost),
			command("list", "", "Each sink, the states it fires on, and where it delivers.", flagList(flagSettingsHost)),
			openFlagged(command("add", "<sink> [--<field>=<value>]...", "Record one sink. A sink already configured is replaced, keeping fields this call does not name.", flagList(
				helped(flagOnly, "States it fires on. Default blocked,error,done."),
				flagSettingsHost,
			))),
			command("remove", "<sink>", "Stop delivering through that sink.", flagList(flagSettingsHost)),
		),
		command("prompt", "", "The entries orch puts in the header of every task it gives an agent, on every harness.", flagList(flagPromptLocal, flagSettingsHost),
			command("list", "", "Each entry of this level's file, numbered.", flagList(flagPromptLocal, flagSettingsHost)),
			command("add", "<text...>", "Add one entry at the end. An entry already there is not added again.", flagList(flagPromptLocal, flagSettingsHost)),
			command("remove", "<n>", "Remove entry <n>, as list numbers it.", flagList(flagPromptLocal, flagSettingsHost)),
			command("clear", "", "Drop every entry this level adds. A file you named stays on disk. With --local, the project falls back to the global entries.", flagList(flagPromptLocal, flagSettingsHost)),
		),
		command("allow", "<key>", "Let an agent write that setting with orch settings.", flagList(flagSettingsHost)),
		command("disallow", "<key>", "Make that setting the human's alone again.", flagList(flagSettingsHost)),
	),
	command("models", "", "Every model each harness can run.", flagList(
		helped(flagHarness, "One harness instead of every enabled one."),
		flag("--preferred", orchd.FlagArityNone, "", "Only the quicklist."),
		flag("--search", orchd.FlagArityOne, "<text>", "Match against spec or label, case-insensitive."),
		flag("--pick", orchd.FlagArityOne, "<index|spec>", "Print one full spec for scripting."),
	)),
	command("notify", "", "Fire every notification sink.", flagList(),
		command("test", "", "Send a synthetic transition through each configured sink.", flagList(flag("--state", orchd.FlagArityOne, "<state>", "The state to fake. Default blocked."))),
	),
	aliased(command("version", "", "Installed version.", flagList()), "-V", "--version"),
	aliased(command("help", "[<command>]", "This map, or one command's detail.", flagList()), "-h", "--help"),
)

// Commands is every orch command, in the order the help map lists them.
var Commands = concatSpecs(observeCommands, dispatchCommands, collectCommands, queueCommands, reviewCommands, agentCommands, tabCommands, maintenanceCommands)

func concatSpecs(groups ...[]orchd.CommandSpec) []orchd.CommandSpec {
	out := []orchd.CommandSpec{}
	for _, group := range groups {
		out = append(out, group...)
	}
	return out
}

// CommandSpec returns the top-level spec a command word names, by name or alias, or nil.
func CommandSpec(word string) *orchd.CommandSpec {
	return cli.FindByNameOrAlias(Commands, word, func(spec orchd.CommandSpec) string { return spec.Name }, func(spec orchd.CommandSpec) *[]string { return spec.Aliases })
}

// ParseCommand parses a command's own argv against its spec. The one parse every `cmd*` does first.
func ParseCommand(name string, args []string) (cli.Invocation, error) {
	spec := CommandSpec(name)
	if spec == nil {
		return cli.Invocation{}, fmt.Errorf("no command spec named %s", name)
	}
	return cli.ParseInvocation(*spec, args, GlobalFlags)
}

// ParseCommandWithoutPositionals parses a command whose grammar has no positional arguments.
func ParseCommandWithoutPositionals(name string, args []string) (cli.Invocation, cli.ParsedFlags, error) {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return cli.Invocation{}, cli.ParsedFlags{}, err
	}
	flags, err := cli.NoPositionals(invocation)
	if err != nil {
		return cli.Invocation{}, cli.ParsedFlags{}, err
	}
	return invocation, flags, nil
}

// ParseCommandJson parses a command and reports whether --json is set.
func ParseCommandJson(name string, args []string) (cli.Invocation, bool, error) {
	invocation, err := ParseCommand(name, args)
	if err != nil {
		return cli.Invocation{}, false, err
	}
	return invocation, invocation.Flags.Has("--json"), nil
}

// FirstPositional is the first positional, else the invocation's usage error.
func FirstPositional(invocation cli.Invocation) (string, error) {
	if len(invocation.Positional) == 0 || invocation.Positional[0] == "" {
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return invocation.Positional[0], nil
}

// TwoWords is an invocation's first two positionals, both required and non-empty, else its usage error.
func TwoWords(invocation cli.Invocation) (string, string, error) {
	positional := invocation.Positional
	if len(positional) < 2 || positional[0] == "" || positional[1] == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return positional[0], positional[1], nil
}
