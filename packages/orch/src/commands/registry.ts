// fallow-ignore-file code-duplication -- declarative command table; similar flag lists are data, not logic.
/** Every orch command, declared once. The parser reads the flags; `orch help` and every usage line read all of it. */

import { DURATION_FORMS } from "../cli/duration.ts";
import { ADAPTER_IDS } from "../types/adapter.ts";
import { BACKEND_IDS } from "../types/backend.ts";
import { FORM_IDS } from "../types/form.ts";
import { parseInvocation } from "../cli/parse.ts";
import { term } from "../policy/vocabulary.ts";
import type { CommandSpec, FlagSpec } from "../protocol/cli.ts";
import type { Invocation } from "../cli/spec.ts";
import { usageError } from "../cli/usage.ts";

const ALL: FlagSpec = { name: "--all", arity: "none", help: "Every agent you may act on, instead of named targets." };
const STEAL: FlagSpec = { name: "--steal", arity: "none", help: "Act on an agent a live foreign holder leases." };
const STEAL_LEASE: FlagSpec = { ...STEAL, help: "Operator-only. Take the lease from a live holder." };
const ENDS_HELD: FlagSpec = { name: "--yes", aliases: ["-y"], arity: "none", help: "Go ahead even though it ends every agent whose PTY orchd holds." };
const SPACE: FlagSpec = { name: "--space", arity: "one", placeholder: "<space>", help: "Only that orch space." };
const REACH_SPACE: FlagSpec = { ...SPACE, help: "Resolve the target in that space. Operator-only outside your own." };
const DRIVE: readonly FlagSpec[] = [STEAL_LEASE, REACH_SPACE];
const RAW: FlagSpec = { name: "--raw", arity: "none", help: "Send the exact prompt, with no worker header." };
const MODEL: FlagSpec = { name: "--model", arity: "one", placeholder: "<model[:thinking]>", help: "Pin the model. A short name expands to the one listed, allowed model that contains it." };
const THINKING: FlagSpec = { name: "--thinking", arity: "one", placeholder: "<level>", help: "Thinking effort: off, minimal, low, medium, high, xhigh, max." };
const HARNESS: FlagSpec = { name: "--harness", arity: "one", placeholder: "<harness>", help: `Harness id: ${ADAPTER_IDS.join(", ")}.` };
const PROMPT_LOCAL: FlagSpec = { name: "--local", arity: "none", help: "Act on this project's entries, beside its settings file, which win over the global ones here." };
const SETTINGS_HOST: FlagSpec = { name: "--host", arity: "one", placeholder: "<host>", help: "Read and write that linked host's global settings from here, as you do this machine's. orch host list names the hosts." };
const PLEXER: FlagSpec = { name: "--plexer", arity: "one", placeholder: "<plexer>", help: `Plexer id: ${BACKEND_IDS.join(", ")}.` };
const DIR: FlagSpec = { name: "--dir", arity: "one", placeholder: "<path>", help: "Directory the agent starts in. Default: the spawner's own." };
const COUNCIL_DIR: FlagSpec = { name: "--dir", arity: "one", placeholder: "<path>", help: "Directory the council was convened from. Default: this one." };
const COUNT: FlagSpec = { name: "-n", arity: "one", placeholder: "<count>", help: "How many." };
const ONLY: FlagSpec = { name: "--only", arity: "one", placeholder: "<state,...>", help: "Keep only rows in these states." };
const HIDE: FlagSpec = { name: "--hide", arity: "one", placeholder: "<state,...>", help: "Drop rows in these states." };

const STREAM_FLAGS: readonly FlagSpec[] = [
  { name: "--agent", arity: "many", placeholder: "<target>", help: "Watch one agent. Repeatable." },
  { ...ALL, help: "Operator-only. Also the other orchs' agents in your space. Never past it." },
  ONLY,
  HIDE,
  { name: "--since-seq", arity: "one", placeholder: "<seq>", help: "Resume after this sequence in the current event log; a replaced or pruned log starts at its current place." },
  { name: "--once", arity: "none", help: "Print what is buffered and exit instead of streaming." },
];

/** Accepted on every command. */
export const GLOBAL_FLAGS: readonly FlagSpec[] = [
  { name: "--help", aliases: ["-h"], arity: "none", help: "Print this command's help." },
  { name: "--json", arity: "none", help: "Machine-readable output." },
  { name: "--stale-ok", arity: "none", help: "Run against a daemon whose code hash differs from the installed build." },
];

const OBSERVE: readonly CommandSpec[] = [
  {
    name: "status", section: "observe",
    summary: "Fleet table with cost and context. The default command.",
    flags: [
      { name: "--capacity", arity: "none", help: "Print only the capacity line." },
      { name: "--human", arity: "none", help: "Render harness and directory details for a person." },
      { ...ALL, help: "Operator-only. Also the other orchs' agents in your space, and panes orch did not spawn." },
      { ...SPACE, help: "Read one named space." },
      { name: "--agent", arity: "one", placeholder: "<target>", help: "Show one agent, whatever its state." },
      ONLY,
      { ...HIDE, placeholder: "<column|state,...>", help: "Drop these columns, and rows in these states." },
      { name: "--live", arity: "none", help: "Full-screen table redrawn on every daemon event. TTY only; q or esc quits." },
    ],
  },
  { name: "whoami", section: "observe", summary: "Who orch sees as the caller in this terminal.", flags: [] },
  {
    name: "orchs", section: "observe", summary: `The live leading ${term("orch")}s you are paired with, and the project each works in. The human sees every one.`, flags: [],
    subcommands: [
      { name: "pair", args: "<orch> <orch>", summary: `Let two leading ${term("orch")}s list and message each other. The human runs it.`, flags: [] },
      { name: "unpair", args: "<orch> <orch>", summary: `End the pair of two leading ${term("orch")}s. The human runs it.`, flags: [] },
    ],
  },
  { name: "monitor", section: "observe", summary: "Push stream of the states an orch acts on. Arm it as a Monitor, one per caller.", flags: STREAM_FLAGS },
  { name: "events", section: "observe", summary: "Every state transition, mid-turn flips included.", flags: STREAM_FLAGS },
  {
    name: "questions", section: "observe",
    summary: "Agents blocked on a question.",
    flags: [{ ...ALL, help: "Operator-only. Every agent on the machine." }],
  },
  {
    name: "runs", section: "observe", args: "[<target>]",
    summary: "Dispatch history, newest first.",
    flags: [{ ...COUNT, help: "How many rows." }],
  },
  {
    name: "logs", section: "observe",
    summary: "Structured diagnosis records. --json emits raw records.",
    flags: [
      { name: "--since", arity: "one", placeholder: "<duration>", help: `Records from then on: ${DURATION_FORMS}. Milliseconds count from the epoch.` },
      { name: "--level", arity: "one", placeholder: "<level>", help: "Exact severity to include." },
      { name: "--agent", arity: "one", placeholder: "<target>", help: "Only that agent's records." },
      { name: "--dispatch", arity: "one", placeholder: "<id>", help: "Only that dispatch's records." },
    ],
  },
];

const DISPATCH: readonly CommandSpec[] = [
  {
    name: "dispatch", section: "dispatch", args: "<target> \"<prompt>\" | --file <path>|-",
    summary: "Send a task onto a clean session. Durable.",
    flags: [
      { name: "--file", arity: "one", placeholder: "<path>|-", help: "Read the prompt from a file, or from stdin with '-'." },
      { name: "--with", arity: "many", placeholder: "<path>", help: "A file or directory the agent opens for context. Must exist." },
      { name: "--keep-context", arity: "none", help: "Send onto the session the agent already has, without clearing it." },
      { name: "--rename", arity: "one", placeholder: "<name>", help: "Rename the agent before sending the task." },
      RAW,
      MODEL,
      THINKING,
      { ...HARNESS, help: "Route through this harness instead of the recorded one." },
      ...DRIVE,
    ],
  },
  {
    name: "message", section: "dispatch", args: "<target>[,<target>...] <text...> | --all <text...>",
    summary: `Put text in front of an agent: your worker, your lead, or a paired ${term("orch")}.`,
    flags: [{ ...ALL, help: "Operator-only. Every live agent you hold." }, ...DRIVE],
    subcommands: [{ name: "read", args: "<code>", summary: "The full text of a message sent to or by you, by the code its monitor line names.", flags: [] }],
  },
  { name: "pipe", section: "dispatch", args: "<target> <target> [\"<instruction>\"]", summary: "Hand the first agent's result to the second.", flags: [] },
  {
    name: "model", section: "dispatch", args: "<target> <model[:thinking]>",
    summary: "Change the model.",
    flags: [{ name: "--no-wait", arity: "none", help: "Return before the agent confirms the change." }, ...DRIVE],
  },
  {
    name: "wait", section: "dispatch", args: "<target>",
    summary: "Block until one agent reaches a state.",
    flags: [
      { name: "--status", arity: "one", placeholder: "<state>", help: "The state to wait for: done, idle, working, blocked. Default done." },
      { name: "--timeout", arity: "one", placeholder: "<duration>", help: `Give up after this long: ${DURATION_FORMS}. A date/time gives up at that instant.` },
    ],
  },
];

const COLLECT: readonly CommandSpec[] = [
  {
    name: "result", section: "collect", args: "<target>...",
    summary: "Each target's result. --json prints one array, one entry per target.",
    flags: [{ ...STEAL, help: "Read an agent a live foreign holder leases." }],
  },
  { name: "tail", section: "collect", args: "<target>", summary: "Last session entries.", flags: [{ ...COUNT, help: "How many entries. Default: the counts.tail setting." }] },
  { name: "peek", section: "collect", args: "<target>", summary: "What is on the pane screen now.", flags: [{ ...COUNT, help: "How many screen lines. Default: the counts.peek setting." }] },
  { name: "attach", section: "collect", args: "<target>", summary: "Watch and type into an agent's live screen, wherever it runs. The detach key leaves it running.", flags: [] },
  { name: "session", section: "collect", args: "<target>", summary: "Session path and stats.", flags: [] },
];

const TAKER: FlagSpec = { name: "--agent", arity: "one", placeholder: "<target>", help: "The agent that takes it. Default: the caller." };
const LANE: FlagSpec = { name: "--lane", arity: "one", placeholder: "<lane>", help: "Only an agent spawned into this lane takes it. Default: only an agent in no lane." };

/** Where a task is filed and who may take it: `queue add` and `queue load` take the same. */
const TASK_FLAGS: readonly FlagSpec[] = [
  { name: "--agent", arity: "one", placeholder: "<target>", help: "Scope the task to one agent." },
  { name: "--pack", arity: "one", placeholder: "<target>", help: "Scope the task to that agent's pack." },
  { ...SPACE, help: "Scope the task to a space." },
  LANE,
  { ...HARNESS, help: "Only an agent on this harness takes it." },
  { ...MODEL, placeholder: "<glob>", help: "Only an agent whose model matches this glob (*haiku*) takes it." },
];

const QUEUE: readonly CommandSpec[] = [
  {
    name: "queue", section: "queue",
    summary: "Durable task queue.",
    flags: [],
    subcommands: [
      {
        name: "add", args: "\"<task text>\"",
        summary: "Add a task and print its id.",
        flags: TASK_FLAGS,
      },
      {
        name: "load", args: "<file>",
        summary: "Add one task per '## ' section of a plan file, in file order. Text above the first section starts every task.",
        flags: TASK_FLAGS,
      },
      { name: "list", summary: "Queued, claimed, and settled tasks.", flags: [] },
      { name: "history", summary: "Completed, failed, and cancelled tasks.", flags: [] },
      { name: "cancel", args: "<id>", summary: "Cancel an unclaimed task.", flags: [] },
      { name: "edit", args: "<id> \"<task text>\"", summary: "Replace an unclaimed task's text.", flags: [] },
      { name: "take-on", args: "<id>", summary: "Claim a task for an agent now.", flags: [TAKER] },
      { name: "reap", args: "<id>", summary: "Delete a settled task.", flags: [] },
      {
        name: "intake", args: "[<space>]",
        summary: "Pull queued tasks into an agent.",
        flags: [{ name: "--close", arity: "none", help: "Close the agent when the intake settles." }, { ...TAKER, help: "The agent that takes them. Default: the caller." }],
      },
    ],
  },
  {
    name: "work", section: "queue",
    summary: "Assign queued tasks to idle agents.",
    flags: [{ name: "--pass", arity: "none", help: "One assignment pass instead of the daemon's loop." }],
  },
];

const REVIEW: readonly CommandSpec[] = [
  {
    name: "review", section: "review",
    summary: "Review finished worktree agents.",
    flags: [],
    subcommands: [
      { name: "list", summary: "Finished worktree agents with commits ahead of their base.", flags: [] },
      { name: "approve", args: "<target>", summary: "Land the branch on its base, close the agent, remove the worktree.", flags: [] },
      {
        name: "reject", args: "<target> -m \"<feedback>\"",
        summary: "Re-dispatch feedback into the same worktree.",
        flags: [{ name: "-m", arity: "one", placeholder: "<feedback>", help: "The feedback to send." }],
      },
    ],
  },
];

const WORKTREE: FlagSpec = { name: "--worktree", arity: "none", help: "A git worktree per agent, forked from the branch checked out here." };
const WORKTREE_PROVIDER: FlagSpec = { name: "--worktree-provider", arity: "one", placeholder: "<git|worktrunk>", help: "The tool that makes it. Implies --worktree. Default: the worktrees.provider setting." };

const TAB_STEAL: FlagSpec = { ...STEAL, help: "Act on a tab holding an agent a live foreign holder leases." };

const AGENTS: readonly CommandSpec[] = [
  {
    name: "spawn", section: "agents", args: "<name>...",
    summary: "One fleet, one command. The names are the agents.",
    flags: [
      { name: "--tab", arity: "one", placeholder: "<tab>", help: "The tab label. Default: a random label like elk-glacier-01." },
      { ...MODEL, arity: "many", help: "The model. One, or one per name." },
      DIR, THINKING,
      { name: "--host", arity: "one", placeholder: "<host>", help: "Run the agents on this host from settings.hosts, in --dir there; inside a plexer a pane here shows each one." },
      { ...HARNESS, arity: "many", help: `Harness id: ${ADAPTER_IDS.join(", ")}. One, or one per name.` },
      { name: "--form", arity: "one", placeholder: `<${FORM_IDS.join("|")}>`, help: `Form for every name: ${FORM_IDS.join(", ")}.` },
      PLEXER,
      { ...SPACE, help: "The orch space the agents join." },
      { name: "--prompt", arity: "many", placeholder: "<text>", help: "The task text. One, or one per name." },
      { name: "--file", arity: "many", placeholder: "<path>|-", help: "The task file. One, or one per name. '-' reads stdin." },
      { name: "--with", arity: "many", placeholder: "[<name>=]<path>", help: "A context file or directory. Must exist." },
      { name: "--tasks", arity: "one", placeholder: "<path>", help: "A JSON array of task strings, one per name." },
      { name: "--read-only", arity: "none", help: "Every agent keeps only the tools that read: no shell, no MCP tool, no extension tool." },
      { name: "--out", arity: "many", placeholder: "<dir>", help: "With --read-only: the one directory an agent may write in. One, or one per name." },
      { ...LANE, help: "The queue lane every agent drains: it takes only tasks filed under that lane." },
      WORKTREE, WORKTREE_PROVIDER,
    ],
  },
  { name: "tile", section: "agents", args: "<tab> <name>", summary: "Add one named agent to an existing tab.", flags: [MODEL, DIR, THINKING, HARNESS, PLEXER, WORKTREE, WORKTREE_PROVIDER] },
  {
    name: "council", section: "agents",
    summary: "Agents on different models review one subject and score it, round by round.",
    flags: [],
    subcommands: [
      {
        name: "convene", args: "<council> [<member>...]",
        summary: "Launch the members read-only and send them round 1. Names no member: the council.models lineup.",
        flags: [
          { name: "--prompt", arity: "one", placeholder: "<text>", help: "What the members review, and what a good one looks like." },
          { name: "--with", arity: "many", placeholder: "<path>", help: "A file or directory the members read. Must exist." },
          { ...MODEL, arity: "many", help: "The model of the members you name. One, or one per member." },
          { ...HARNESS, arity: "many", help: `Harness of the members you name: ${ADAPTER_IDS.join(", ")}. One, or one per member.` },
          THINKING,
          { ...DIR, help: "Directory the council is convened from, and its members start in. Default: this one." },
          { name: "--form", arity: "one", placeholder: `<${FORM_IDS.join("|")}>`, help: `Form for every member: ${FORM_IDS.join(", ")}.` },
          PLEXER,
          { ...SPACE, help: "The orch space the members join." },
          { name: "--tab", arity: "one", placeholder: "<tab>", help: "The members' tab. Default: the council's name." },
        ],
      },
      {
        name: "round", args: "<council> <text...>",
        summary: "Send the next round onto each member's conversation. The text says what changed.",
        flags: [{ name: "--with", arity: "many", placeholder: "<path>", help: "A file or directory the members read. Must exist." }, COUNCIL_DIR],
      },
      {
        name: "message", args: "<council> <text...>",
        summary: "Message every member still writing the current round, mid-round. A ruling the members must hold to.",
        flags: [COUNCIL_DIR],
      },
      { name: "scores", args: "<council>", summary: "Each member's score for each round, with what its runs cost.", flags: [COUNCIL_DIR] },
      { name: "close", args: "<council>", summary: "Close the council and every member still running.", flags: [COUNCIL_DIR] },
    ],
  },
  {
    name: "rename", section: "agents", args: "<target> <name>",
    summary: "Set the agent name. --pane sets the border label.",
    flags: [{ name: "--pane", arity: "none", help: "Set only the pane border label and leave the agent name alone." }, STEAL],
  },
  { name: "reset", aliases: ["new"], section: "agents", args: "<target>... | --all", summary: "Fresh session, same agent (alias: new).", flags: [ALL, MODEL, THINKING, STEAL] },
  { name: "reload", section: "agents", args: "<target>... | --all", summary: "Live-reload code after a rebuild.", flags: [ALL, STEAL] },
  {
    name: "restart", section: "agents", args: "<target>... | --all",
    summary: "Relaunch the harness process.",
    flags: [
      ALL,
      { ...HARNESS, help: "Relaunch on this harness. Default: the recorded one." },
      { ...MODEL, help: "Model for the relaunch. Required when --harness changes the harness." },
      { name: "--form", arity: "one", placeholder: "<tui|acp|server>", help: "Relaunch in this form, resuming the recorded session. Default: the agent's current form." },
      STEAL,
    ],
  },
  {
    name: "close", aliases: ["kill"], section: "agents", args: "<target>... | --all",
    summary: "Close (alias: kill).",
    flags: [
      { ...ALL, help: "Your own tree: every agent you spawned or adopted, at any depth. Never you." },
      { name: "--stream", arity: "none", help: "Also kill your 'orch monitor' or 'orch events' stream." },
    ],
  },
  { name: "abort", section: "agents", args: "<target> [<text...>]", summary: "Cancel the current turn, then message the text.", flags: [] },
  { name: "detach", section: "agents", args: "<target>", summary: "Release the lease. The agent keeps running.", flags: [STEAL_LEASE] },
  { name: "adopt", section: "agents", args: "[<target>...] | --all", summary: "List orphans, or take the named ones.", flags: [{ ...ALL, help: "Every orphan." }, STEAL_LEASE] },
  {
    name: "reap", section: "agents", args: "[<target>]",
    summary: "Delete an agent record.",
    flags: [{ name: "--dead", arity: "none", help: "Sweep every provably dead agent without asking." }],
  },
  {
    name: "grant", section: "agents", args: "[<id>]",
    summary: "Approve an action an agent was refused.",
    flags: [],
    subcommands: [
      { name: "list", summary: "What is waiting for approval.", flags: [] },
      { name: "test", summary: "Check that your signer works: sign a request that approves nothing.", flags: [] },
    ],
  },
  { name: "lock", section: "agents", args: "-- '<command>'", summary: "Run a locked or gated command once orchd allows it.", flags: [] },
  { name: "focus", section: "agents", args: "<target>", summary: "Jump the user's view to that pane.", flags: [STEAL] },
  {
    name: "zoom", section: "agents", args: "<target>",
    summary: "Zoom the pane full-tab. Default: flip.",
    flags: [{ name: "--zoom", arity: "none", help: "Zoom in." }, { name: "--no-zoom", arity: "none", help: "Zoom out." }, STEAL],
  },
  {
    name: "move", section: "agents", args: "<target> --tab <tab> | --new-tab",
    summary: "Move a pane to another tab.",
    flags: [
      { name: "--tab", arity: "one", placeholder: "<tab>", help: "The tab to move into." },
      { name: "--split", arity: "one", placeholder: "<right|down>", help: "Where the pane lands in that tab." },
      { name: "--new-tab", arity: "none", help: "Move into a fresh tab." },
      { name: "--label", arity: "one", placeholder: "<label>", help: "Label for the fresh tab." },
      STEAL,
    ],
  },
  { name: "keys", section: "agents", args: "<target> <key>...", summary: "Send raw keys.", flags: [STEAL] },
  {
    name: "pane", section: "agents",
    summary: "Raw panes, for scripts.",
    flags: [],
    subcommands: [{ name: "list", summary: "List panes.", flags: [{ ...ALL, help: "Operator-only. Also panes orch did not spawn." }] }],
  },
];

const TABS: readonly CommandSpec[] = [
  {
    name: "tab", section: "tabs",
    summary: "Tab management.",
    flags: [],
    subcommands: [
      { name: "list", summary: "List tabs.", flags: [{ ...ALL, help: "Also tabs outside the plexer grouping your pane is in." }] },
      {
        name: "new",
        summary: "Create a tab. Prints the root pane id. Never steals focus.",
        flags: [
          { name: "--label", arity: "one", placeholder: "<label>", help: "The tab label." },
          { ...SPACE, help: "The orch space to create it in." },
          { ...DIR, help: "Directory the root pane starts in." },
        ],
      },
      { name: "rename", args: "<tab> <label>", summary: "Relabel a tab.", flags: [TAB_STEAL] },
      { name: "close", args: "<tab>", summary: "Close a tab.", flags: [TAB_STEAL] },
      { name: "focus", args: "<tab>", summary: "Jump the user's view to that tab.", flags: [TAB_STEAL] },
    ],
  },
  {
    name: "space", section: "tabs",
    summary: "orch's own grouping of related work.",
    flags: [],
    subcommands: [
      { name: "list", summary: "List spaces by name.", flags: [] },
      { name: "create", args: "<name>", summary: "Create a space, and its home where one can be held.", flags: [] },
      { name: "rename", args: "<space> <name>", summary: "Rename a space, and its home where it has one.", flags: [] },
      { name: "delete", args: "<space>", summary: "Delete an empty space, closing its home.", flags: [] },
      { name: "focus", args: "<space>", summary: "Focus a space's home.", flags: [] },
    ],
  },
];

const MAINTENANCE: readonly CommandSpec[] = [
  {
    name: "daemon", section: "maintenance",
    summary: "The resident daemon (orchd).",
    flags: [],
    subcommands: [
      {
        name: "start",
        summary: "Spawn orchd detached.",
        flags: [{ name: "--fg", aliases: ["--foreground"], arity: "none", help: "Keep it attached to this terminal." }],
      },
      { name: "stop", summary: "SIGTERM the daemon that holds this ORCH_DIR's lock. Ends every agent it holds.", flags: [ENDS_HELD] },
      { name: "status", summary: "pid, uptime, code hash, transport, held agents, and subsystem health.", flags: [] },
      { name: "reload", summary: "Re-exec the daemon on the freshly installed code. Ends every agent it holds.", flags: [ENDS_HELD] },
    ],
  },
  {
    name: "host", section: "maintenance",
    summary: "Other machines orch runs agents on, and the SSH link to each.",
    flags: [],
    subcommands: [
      { name: "list", summary: "Each configured host, its link, and when it was last seen.", flags: [] },
      {
        name: "add", args: "<host>", summary: "Add a host: confirm its key, and get the line that lets orch in.",
        flags: [
          { name: "--dest", arity: "one", placeholder: "<user@host>", help: "Where ssh connects. The host may be an IP, a tailnet name, or any name DNS resolves." },
          { name: "--port", arity: "one", placeholder: "<port>", help: "ssh port, when not 22." },
          { name: "--shell", arity: "one", placeholder: "<posix|wsl|windows>", help: "Where orch runs there; on a Windows host, add asks when this is not given." },
        ],
      },
      { name: "key", args: "<host>", summary: "Print the authorized_keys line that lets orch into a host.", flags: [] },
      { name: "check", args: "<host>", summary: "Bring a host's link up and say which machine answered.", flags: [] },
      { name: "forget", args: "<host>", summary: "Forget which machine a host name meant, after that machine was replaced.", flags: [] },
      { name: "serve", summary: "The far end of a link. orchd runs it over ssh.", flags: [{ name: "--origin", arity: "one", placeholder: "<host-id>", help: "The host whose orchd holds the link, pinned by the forced command." }] },
    ],
  },
  {
    name: "doctor", section: "maintenance",
    summary: "Check the install and fix it.",
    flags: [
      { name: "--fix", arity: "none", help: "On a TTY, open the fix menu." },
      { name: "--yes", aliases: ["-y"], arity: "none", help: "Apply every fix unattended. How CI and non-TTY repairs run." },
    ],
  },
  {
    name: "update", section: "maintenance",
    summary: "Install the newest orch on your release channel, then restart orchd on it. Ends every agent orchd holds.",
    flags: [
      { name: "--check", arity: "none", help: "Only say whether a newer orch is out." },
      ENDS_HELD,
    ],
  },
  {
    name: "clean", section: "maintenance",
    summary: "Remove dead agent dirs and orphaned worktrees.",
    flags: [
      { name: "--all", arity: "none", help: "Also delete every dead agent's records and history. With --worktrees, discard unmerged work." },
      { name: "--worktrees", arity: "none", help: "Also remove orphaned worktrees that are empty or merged." },
    ],
  },
  {
    name: "setup", section: "maintenance",
    summary: "Onboarding wizard.",
    flags: [
      { ...HARNESS, placeholder: "<harness,...>", help: "The harnesses to enable. The first is the default." },
      { ...PLEXER, placeholder: "<plexer,...>", help: "The plexers to enable. The first is the default." },
      { ...MODEL, arity: "many", placeholder: "<harness>=<model[:thinking]>", help: "Launch model per harness. A bare model applies only where that harness lists it." },
      { name: "--runtime", arity: "one", placeholder: "<runtime>", help: "The JS runtime orch runs under." },
      { name: "--yes", aliases: ["-y"], arity: "none", help: "Never prompt. Missing dependencies are reported unless --install." },
      { name: "--install", arity: "none", help: "Install every missing dependency without asking." },
      { name: "--no-install", arity: "none", help: "Report what is missing without installing." },
      { name: "--copy", arity: "none", help: "Copy shims instead of symlinking." },
      { name: "--skills", arity: "none", help: "Install orch's packaged skills without asking." },
      { name: "--no-skills", arity: "none", help: "Skip the skills without asking." },
      { name: "--refresh", arity: "none", help: "Ask every harness for its models again instead of using the stored catalogues." },
      { name: "--smoke", arity: "none", help: "Spawn one headless agent at the end to prove the install." },
    ],
  },
  {
    name: "settings", section: "maintenance", args: "[<key> [<value>]]",
    summary: "Every effective setting and its source.",
    flags: [{ ...HARNESS, help: "Switch the default harness." }, { ...PLEXER, help: "Switch the default plexer." },
      { name: "--local", arity: "none", help: "Act on this project's own file (the project.file setting names it), whose values override the global file here only. Without it, a write, a clear or an edit in the editor goes to the global file every project inherits. With no key, opens the same editor writing the local file, or off a terminal lists the local file's values." },
      { name: "--clear", arity: "none", help: "Remove the key so it falls back: from the global file to the default, or with --local from the local file to the global value." }, SETTINGS_HOST],
    subcommands: [
      {
        name: "models",
        summary: "Re-pick, per harness: launch model, picker quicklist, and the launchable set.",
        flags: [
          { ...HARNESS, help: "One harness instead of every enabled one." },
          { ...MODEL, placeholder: "<harness>=<model[:thinking]>" },
          { name: "--refresh", arity: "none", help: "Ask the harnesses again instead of using the stored catalogues." },
          SETTINGS_HOST,
        ],
      },
      {
        name: "thinking", args: "[<level>]",
        summary: "Thinking effort for every launch, independent of the model.",
        flags: [
          { ...HARNESS, help: "Set or clear that harness's override instead of the global default." },
          { name: "--clear", arity: "none", help: "Remove the override named by --harness." }, SETTINGS_HOST,
        ],
      },
      {
        name: "skills",
        summary: "Turn the skill install on or off and choose where it writes.",
        flags: [
          { name: "--skills", arity: "none", help: "Write every packaged skill now." },
          { name: "--no-skills", arity: "none", help: "Record the refusal and leave files already there alone." },
          { name: "--store", arity: "one", placeholder: "<path>", help: "The one directory holding the real files. Default ~/.agents/skills." },
          { name: "--link", arity: "one", placeholder: "<path>[,<path>...]", help: "Harness directories symlinked into the store. Default: the skills directory of each enabled harness that has its own." },
          SETTINGS_HOST,
        ],
      },
      {
        name: "notify",
        summary: "The sinks orchd delivers notifications through.",
        flags: [SETTINGS_HOST],
        subcommands: [
          { name: "list", summary: "Each sink, the states it fires on, and where it delivers.", flags: [SETTINGS_HOST] },
          {
            name: "add", args: "<sink> [--<field>=<value>]...",
            summary: "Record one sink. A sink already configured is replaced, keeping fields this call does not name.",
            flags: [{ ...ONLY, help: "States it fires on. Default blocked,error,done." }, SETTINGS_HOST],
            openFlags: true,
          },
          { name: "remove", args: "<sink>", summary: "Stop delivering through that sink.", flags: [SETTINGS_HOST] },
        ],
      },
      {
        name: "prompt",
        summary: "The entries orch puts in the header of every task it gives an agent, on every harness.",
        flags: [PROMPT_LOCAL, SETTINGS_HOST],
        subcommands: [
          { name: "list", summary: "Each entry of this level's file, numbered.", flags: [PROMPT_LOCAL, SETTINGS_HOST] },
          { name: "add", args: "<text...>", summary: "Add one entry at the end. An entry already there is not added again.", flags: [PROMPT_LOCAL, SETTINGS_HOST] },
          { name: "remove", args: "<n>", summary: "Remove entry <n>, as list numbers it.", flags: [PROMPT_LOCAL, SETTINGS_HOST] },
          { name: "clear", summary: "Drop every entry this level adds. A file you named stays on disk. With --local, the project falls back to the global entries.", flags: [PROMPT_LOCAL, SETTINGS_HOST] },
        ],
      },
      { name: "allow", args: "<key>", summary: "Let an agent write that setting with orch settings.", flags: [SETTINGS_HOST] },
      { name: "disallow", args: "<key>", summary: "Make that setting the human's alone again.", flags: [SETTINGS_HOST] },
    ],
  },
  {
    name: "models", section: "maintenance",
    summary: "Every model each harness can run.",
    flags: [
      { ...HARNESS, help: "One harness instead of every enabled one." },
      { name: "--preferred", arity: "none", help: "Only the quicklist." },
      { name: "--search", arity: "one", placeholder: "<text>", help: "Match against spec or label, case-insensitive." },
      { name: "--pick", arity: "one", placeholder: "<index|spec>", help: "Print one full spec for scripting." },
    ],
  },
  {
    name: "notify", section: "maintenance",
    summary: "Fire every notification sink.",
    flags: [],
    subcommands: [
      {
        name: "test",
        summary: "Send a synthetic transition through each configured sink.",
        flags: [{ name: "--state", arity: "one", placeholder: "<state>", help: "The state to fake. Default blocked." }],
      },
    ],
  },
  { name: "version", aliases: ["-V", "--version"], section: "maintenance", summary: "Installed version.", flags: [] },
  { name: "help", aliases: ["-h", "--help"], section: "maintenance", args: "[<command>]", summary: "This map, or one command's detail.", flags: [] },
];

export const COMMANDS: readonly CommandSpec[] = [...OBSERVE, ...DISPATCH, ...COLLECT, ...QUEUE, ...REVIEW, ...AGENTS, ...TABS, ...MAINTENANCE];

/** The top-level spec a command word names, by name or alias. */
export function commandSpec(word: string): CommandSpec | undefined {
  return COMMANDS.find((spec) => spec.name === word || spec.aliases?.includes(word));
}

/** A command's own argv for a command that takes no positional, refused with its usage when one is given. */
export function parseCommandWithoutPositionals(name: string, args: readonly string[]): Invocation {
  const invocation = parseCommand(name, args);
  if (invocation.positional.length > 0) throw usageError(invocation);
  return invocation;
}

/** A command's own argv, parsed against its spec. The one parse every `cmd*` does first. */
export function parseCommand(name: string, args: readonly string[]): Invocation {
  const spec = commandSpec(name);
  if (spec === undefined) throw new Error(`no command spec named ${name}`);
  return parseInvocation(spec, args, GLOBAL_FLAGS);
}

/** An invocation's first two positionals, both required and non-empty, else its usage error. */
export function twoWords(invocation: Invocation): [string, string] {
  const [first, second] = invocation.positional;
  if (!first || !second) throw usageError(invocation);
  return [first, second];
}

/** A command's own argv, and whether it asked for --json. */
export function parseCommandJson(name: string, args: readonly string[]): { invocation: Invocation; json: boolean } {
  const invocation = parseCommand(name, args);
  return { invocation, json: invocation.flags.has("--json") };
}

/** The first positional, refused with the command's usage when it is missing or empty. */
export function firstPositional(invocation: Invocation): string {
  const target = invocation.positional[0];
  if (target === undefined || target === "") throw usageError(invocation);
  return target;
}
