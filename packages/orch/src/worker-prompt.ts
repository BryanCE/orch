// Leaf module: the bundled harness artifacts (each extensions/<harness>/index.ts and
// friends) import `prepareWorkerTask` from here, so nothing in this file may
// reach the store's sqlite graph (Rule 6). The two helpers that answer from the
// store — `maySpawnBelow` and `workerHeaderContextOf` — live in policy/spawner.ts.
import { truncate } from "./text.ts";
import { term } from "./policy/vocabulary.ts";
import { commandIn } from "./policy/command-paths.ts";
import { echoesPrompts } from "./shared/harness.ts";
import type { ExtensionRole } from "./types/adapter.ts";
import type { ReadOnly } from "./policy/read-only.ts";
import type { PromptEntry } from "./settings/append-system.ts";
import type { ContextReference, WorkerHeaderContext, WorkerRules } from "./types/core.ts";
import type { OrchSettings } from "./types/settings.ts";

/** The rules this machine puts in every worker header, whoever launched the worker. */
export function workerRules(settings: OrchSettings): WorkerRules {
  return { gatedCommands: settings.gated_commands, verifyCommands: settings.workers.verify_commands, workerPeerTools: settings.fleet.worker_peer_tools };
}

/** Always-on worker header: the agent works for its lead and takes its questions there, however it was launched. */
const WORKER_HEADER_LEAD = `[orch worker] You work for a lead ${term("orch")}. Keep working to the end of the task; every question goes to the ${term("orch")}, not to a person.`;

/** What a worker with a shell is told about verifying its own work. */
const WORKER_HEADER_VERIFY = " Verify the files you edited before you report; a task that edits no file runs no verify command.";

/** What every worker is told about orch's verbs and the size of its slice. */
const WORKER_HEADER_RULES =
  " Every orch verb (spawn, dispatch, close, reset, status) stays forbidden." +
  " Do the work yourself. A slice too big for one agent is reported back, not split by you.";

/** What a read-only worker is told in place of the verify rules: it has no shell to run them. */
function readOnlyClause(readOnly: ReadOnly): string {
  return " You are read-only: you have the tools that read files, and no shell."
    + (readOnly.out === null ? " You change no file. Your final reply is your result." : ` You write files only inside ${readOnly.out}.`);
}

/** Names the commands that verify a slice; falls back to the repository's own when the user declared none. */
function verifyCommandsClause(verifyCommands: readonly string[], cwd: string | undefined, getenv: (name: string) => string | undefined): string {
  if (verifyCommands.length === 0) return " Run the tests and typechecks this repository already has.";
  const commands = cwd === undefined ? verifyCommands : verifyCommands.map((command) => commandIn(command, cwd, getenv("WSL_DISTRO_NAME")));
  return ` Verify with, over only the files you edited: ${commands.join(", ")}.` + (cwd === undefined ? "" : ` Work only inside ${cwd}.`);
}

/** Where a worker sits, as the header needs it. */
export interface WorkerPlace {
  readonly environment: { readonly cwd: string; readonly branch: string | null };
}

export function workerPlaceContext(place: WorkerPlace | undefined): Pick<WorkerHeaderContext, "cwd" | "worktreeBranch"> {
  if (place === undefined) return {};
  const { cwd, branch } = place.environment;
  return { cwd, ...(branch === null ? {} : { worktreeBranch: branch }) };
}

/** Review reads commits, so a worker in a worktree is told uncommitted work reaches nobody. */
function worktreeClause(branch: string | undefined): string {
  return branch === undefined ? "" : ` You run in your own git worktree on branch ${branch}. Commit your work to that branch before you report: review reads commits and nothing else.`;
}

/** Tell the worker whether it may create another provenance level. */
function workerSpawnClause(maySpawn: boolean): string {
  return maySpawn ? " You may `orch spawn`; your children may not." : " Never spawn subagents.";
}

/** Appended only for adapters that support orch's blocking ask flow. */
const WORKER_HEADER_ASK_CLAUSE =
  ` For any decision you cannot make yourself, call orch_ask and wait for the ${term("orch")}. NEVER use ask-user/question tools.`;

/** Appended for a session whose question ends its turn: the answer arrives as the next prompt. */
const WORKER_HEADER_TURN_ASK_CLAUSE =
  ` For any decision you cannot make yourself, end your turn with the question as your last line, and the ${term("orch")} answers it as your next prompt. NEVER use ask-user/question tools.`;

function askClause(extension: ExtensionRole | undefined): string {
  const bridge = extension?.bridge;
  if (bridge?.takes.includes("answer") === true) return bridge.asks === "tool" ? WORKER_HEADER_ASK_CLAUSE : WORKER_HEADER_TURN_ASK_CLAUSE;
  return extension !== undefined && echoesPrompts(extension) ? WORKER_HEADER_TURN_ASK_CLAUSE : "";
}

/**
 * Appended only when BOTH sides of the reply can carry it: this worker's bridge
 * has the peer tools, and the spawner is live; orchd queues mail for it. A worker's
 * own bridge says nothing about whether whoever launched it can receive mail — a
 * harness session that orchestrates a fleet from outside orch never does, and telling its workers
 * to `orch_send target "spawner"` sent every one of them into a refusal they then
 * had to reason their way out of.
 */
const WORKER_HEADER_SPAWNER_CLAUSE =
  ` End your turn with your final report as your last reply; orch delivers it to the ${term("orch")}.`;

/** Appended to the spawner clause for a session that has the peer tools: a lead, or a worker the settings give them to. */
const WORKER_HEADER_SEND_CLAUSE =
  ` Use orch_send target "spawner" (or its name) only for a question, blocker, or finding the ${term("orch")} needs before the task ends.` +
  " Never relay through siblings.";

/** Whether the session has the peer tools: its bridge carries orch's tools, and it may spawn or the
 *  settings give them to workers. */
function hasPeerTools(extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext>): boolean {
  return extension?.bridge?.asks === "tool" && (context.maySpawn === true || context.workerPeerTools === true);
}

/** Appended when the spawner's inbox is not reachable: the result is collected from presence. */
const WORKER_HEADER_NO_SPAWNER_CLAUSE =
  " finish, write your result, END the turn - orch collects your final reply as your result;" +
  " NEVER route a report through another agent.";

/** Names the commands only the human may allow; empty when the user declared none. */
function gatedCommandsClause(gatedCommands: readonly string[]): string {
  if (gatedCommands.length === 0) return "";
  return ` These commands need the human's approval: ${gatedCommands.join(", ")}.` +
    ` A run is refused with a request id; report that id to the ${term("orch")} and run the exact command again only once it is approved.`;
}

/** The user's entries, one after another under the header. An entry holds no blank line, so
 *  the header still ends at the first one and `stripWorkerHeader` cuts there. */
function appendedClause(entries: readonly PromptEntry[]): string {
  return entries.length === 0 ? "" : `\n${entries.join("\n")}`;
}

/** Compose the worker header, then the user's own entries for every agent. */
export function workerHeaderFor(extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext> = {}, getenv: (name: string) => string | undefined = () => undefined): string {
  return workerRulesHeader(extension, context, getenv) + appendedClause(context.appendedEntries ?? []);
}

/** The worker rules line, from the session's extension and this spawn's reachable peers. */
function workerRulesHeader(extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext>, getenv: (name: string) => string | undefined): string {
  const ask = askClause(extension);
  const spawner = extension?.bridge && context.spawnerRepliable
    ? WORKER_HEADER_SPAWNER_CLAUSE + (hasPeerTools(extension, context) ? WORKER_HEADER_SEND_CLAUSE : "")
    : context.spawnerRepliable ? "" : WORKER_HEADER_NO_SPAWNER_CLAUSE;
  if (context.readOnly !== undefined) {
    return WORKER_HEADER_LEAD + readOnlyClause(context.readOnly) + WORKER_HEADER_RULES + workerSpawnClause(false) + ask + spawner;
  }
  return WORKER_HEADER_LEAD + WORKER_HEADER_VERIFY + WORKER_HEADER_RULES
    + verifyCommandsClause(context.verifyCommands ?? [], context.cwd, getenv)
    + worktreeClause(context.worktreeBranch)
    + workerSpawnClause(context.maySpawn === true)
    + ask + spawner + gatedCommandsClause(context.gatedCommands ?? []);
}

/** A task that opens with `lead`, cut at its first blank line. Null when it opens otherwise. */
function leadBlock(task: string, lead: string): { readonly block: string; readonly rest: string } | null {
  if (!task.startsWith(lead)) return null;
  const separator = task.indexOf("\n\n");
  return separator === -1 ? { block: task, rest: "" } : { block: task.slice(0, separator), rest: task.slice(separator + 2) };
}

/** Strip the composed worker header (base + any clauses) from a dispatched task's text. */
export function stripWorkerHeader(task: string): string {
  return leadBlock(task, WORKER_HEADER_LEAD)?.rest ?? task;
}

const CONTEXT_REFERENCES_LEAD =
  "Context for this task lives at the paths below. Open a path only when the task needs it; do not read them all up front.";

function contextReferenceLine(reference: ContextReference): string {
  return reference.kind === "directory"
    ? `- ${reference.path} (directory: list it, then open only the files that apply)`
    : `- ${reference.path}`;
}

/**
 * The task text for one agent: where its context lives, then the instructions.
 *
 * The references belong to the TASK, never to the header. `stripWorkerHeader` cuts
 * the header off a stored task, and a reference cut out of the record leaves a task
 * nobody can read back.
 */
export function taskWithReferences(instructions: string, references: readonly ContextReference[]): string {
  if (references.length === 0) return instructions;
  return `${CONTEXT_REFERENCES_LEAD}\n${references.map(contextReferenceLine).join("\n")}\n\n${instructions}`;
}

/** Maximum stored task length after the worker header is removed. */
export const TASK_MAX = 200;

/** The instructions ahead of the context references, so a truncated record keeps what the agent was told to do. */
function instructionsFirst(task: string): string {
  const references = leadBlock(task, CONTEXT_REFERENCES_LEAD);
  return references?.rest ? `${references.rest}\n\n${references.block}` : task;
}

/** Normalize a dispatched task before storing it: strip the header, put the instructions first, then truncate. */
export function prepareWorkerTask(task: string): string {
  return truncate(instructionsFirst(stripWorkerHeader(task)), TASK_MAX);
}

export function workerPrompt(prompt: string, raw: boolean, extension: ExtensionRole | undefined, context: Partial<WorkerHeaderContext> = {}, getenv: (name: string) => string | undefined = () => undefined): string {
  return raw ? prompt : `${workerHeaderFor(extension, context, getenv)}\n\n${prompt}`;
}
