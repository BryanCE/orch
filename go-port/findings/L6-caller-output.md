# L6 — caller credential and CLI output

## Caller credential

`CallerCredential` is `z.infer<typeof CALLER>`; `CALLER` has three required fields (`packages/orch/src/protocol/shapes/caller.ts:45-49`):

| Field | Type / meaning |
|---|---|
| `launch` | `string \| null`: launched agent id, otherwise null |
| `session` | `CallerSession \| null`; `CallerSession` is `{ harnessId: string; sessionId: string \| null; pid: number \| null }` (`caller.ts:8-12`) |
| `pid` | positive integer: calling process pid |

`callerCredential()` and its direct process-pid helper (`packages/orch/src/identity/credential.ts:6-17`):

```ts
export function sessionProcessPid(session: CallerSession | null): number {
  return session?.pid ?? process.ppid;
}

/** Everything the caller's own environment says, read once, sent to orchd. orchd reads
 *  the process's start token and host itself: the CLI never probes a process. */
export function callerCredential(): CallerCredential {
  const session = callerSession();
  return { launch: launchCredential(), session, pid: sessionProcessPid(session) };
}
```

Launch credential, including the environment read and malformed-value refusal (`packages/orch/src/identity/launch.ts:5-31`):

```ts
export const LAUNCH_ENV = "ORCH_AGENT_ID";

export type LaunchCredential =
  | { readonly kind: "absent" }
  | { readonly kind: "malformed"; readonly value: string }
  | { readonly kind: "ok"; readonly id: AgentId };

export function readLaunchCredential(): LaunchCredential {
  const value = process.env[LAUNCH_ENV];
  if (value === undefined || value === "") return { kind: "absent" };
  if (isAgentId(value)) return { kind: "ok", id: value };
  return { kind: "malformed", value };
}

export function launchCredential(): AgentId | null {
  const launch = readLaunchCredential();
  switch (launch.kind) {
    case "absent":
      return null;
    case "ok":
      return launch.id;
    case "malformed":
      throw new CommandRefusal(`${LAUNCH_ENV} is set but is not an agent id: ${JSON.stringify(launch.value)}`);
    default: {
      const exhaustive: never = launch;
      throw new Error(`Unhandled launch credential kind: ${String(exhaustive)}`);
    }
  }
}
```

Session detection (`packages/orch/src/shared/session-env.ts:29-72`):

```ts
export const HARNESS_SESSION_ENV = {
  pi: PI_SESSION_ENV,
  omp: OMP_SESSION_ENV,
  codex: CODEX_SESSION_ENV,
  claude: CLAUDE_SESSION_ENV,
  opencode: OPENCODE_SESSION_ENV,
} as const;

interface SessionEnvironment {
  readonly id: string;
  readonly marker: string | undefined;
  readonly sessionId: string | undefined;
  readonly sessionPid: string | undefined;
}

export function callerSession(adapters: readonly AgentAdapter[] = []): CallerSession | null {
  const candidates: readonly SessionEnvironment[] = adapters.length > 0
    ? adapters.map((adapter) => ({ id: adapter.id, marker: adapter.sessionEnvMarker, sessionId: adapter.sessionIdEnv, sessionPid: adapter.sessionPidEnv }))
    : Object.entries(HARNESS_SESSION_ENV).map(([id, env]) => ({ id, marker: env.marker, sessionId: "sessionId" in env ? env.sessionId : undefined, sessionPid: "sessionPid" in env ? env.sessionPid : undefined }));
  const marked = candidates.find((adapter) =>
    adapter.marker !== undefined && optionalString(process.env[adapter.marker]) !== undefined);
  if (!marked) return null;
  const sessionId = marked.sessionId ? optionalString(process.env[marked.sessionId]) ?? null : null;
  const rawPid = marked.sessionPid ? optionalString(process.env[marked.sessionPid]) : undefined;
  const pid = rawPid !== undefined && /^[0-9]+$/.test(rawPid) ? Number(rawPid) : null;
  return { harnessId: marked.id, sessionId, pid: pid !== null && pid > 0 ? pid : null };
}
```

The helpers called transitively by this credential path are:

```ts
export function isAgentId(value: unknown): value is AgentId {
  return typeof value === "string" && ID_PATTERN.test(value);
}
```

(`packages/orch/src/shared/agent-id.ts:47-51`)

```ts
export function optionalString(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}
```

(`packages/orch/src/util.ts:212-214`). `process.ppid` is used if the session does not supply a valid positive pid (`credential.ts:6-8`); no CLI process probing occurs. Environment variables read by this path: `ORCH_AGENT_ID`; then the marker of each candidate until the first present string, and that selected harness's session id / pid variables as applicable (`session-env.ts:54-69`). Exact harness declarations:

- pi marker `PI_CODING_AGENT`; session id `PI_SESSION_ID`; no session pid (`packages/orch/extensions/pi/session-env.ts:1-2`).
- omp marker and session id `OMP_SESSION_ID`; no session pid (`extensions/omp/session-env.ts:1-2`).
- Codex marker and session pid `CODEX_PID`; no session id (`extensions/codex/session-env.ts:1-2`). This pid also identifies the session process.
- Claude marker `CLAUDECODE`, session id `CLAUDE_CODE_SESSION_ID`, session pid `CLAUDE_PID` (`extensions/claude/session-env.ts:1-2`).
- OpenCode marker `OPENCODE`, session id `OPENCODE_SESSION_ID`; no session pid (`extensions/opencode/session-env.ts:1-2`).

Candidate priority is pi, omp, codex, claude, opencode, as declared in `session-env.ts:29-35`. A marker is detected when its env value is a string (even empty); optional session pid is accepted only as digits and then only if positive (`session-env.ts:59-69`).

## HTTP caller header

Header name is exactly `orch-caller` (`packages/orch/src/protocol/http.ts:17`). Header parsing lowercases the header name and trims its value; the recognized header saves the raw text (`packages/orch/src/daemon/server/http-envelope.ts:96-103`):

```ts
function withHeader(head: Head, line: string): Head {
  const colon = line.indexOf(":");
  const name = line.slice(0, colon).trim().toLowerCase();
  const text = line.slice(colon + 1).trim();
  if (name === "content-length") return { ...head, length: /^\\d+$/.test(text) && Number.isSafeInteger(Number(text)) ? Number(text) : undefined };
  if (name === "authorization") return { ...head, bearer: text.replace(/^Bearer +/i, "") };
  if (name === CALLER_HEADER) return { ...head, caller: text };
  return head;
}
```

At body processing, absent header means `caller` remains `undefined`; present header is JSON-parsed, and malformed JSON gets `400 Bad Request` with an empty body and connection close. Parsed caller is passed to `routeParams` (`http-envelope.ts:119-143`):

```ts
  let caller: unknown;
  if (call.caller !== undefined) {
    try {
      caller = JSON.parse(call.caller);
    } catch {
      return refuse(socket, "400 Bad Request");
    }
  }
  const params = routeParams(call.match.method, { query: call.query, body: bodyParams, pathParams: call.match.pathParams, caller });
```

Absent is not rejected at header level; the route's params schema decides whether caller is required. Malformed JSON is rejected before RPC dispatch. `refuse` writes the status line with `Content-Length: 0`, `Connection: close`, and ends the socket (`http-envelope.ts:71-75`).

## `whoami`

The command source (`packages/orch/src/commands/whoami.ts:14-91`), including text formatting:

```ts
function callerWords(self: CallerSelf, caller: CallerCredential): string {
  if (self.kind === "operator") return "the human (operator)";
  if (self.kind === "agent") return "a spawned agent";
  return `a ${caller.session?.harnessId ?? "harness"} session`;
}

function rowLines(self: CallerSelf, view: AgentView): string[] {
  const { environment, tuning } = view;
  return [
    `harness ${view.harnessId}, label ${view.label ?? "none"}, created ${formatTimestamp(view.createdAt)}`,
    `role ${term(roleOf(view))}, space ${self.space ?? "none"}, depth ${self.depth}, spawned by ${view.spawnedByName ?? "nobody"}`,
    `held by ${view.heldBy === null ? "nobody" : `${view.heldBy.orchId} since ${formatTimestamp(view.heldBy.since)}`}`,
    `cwd ${view.environment.cwd}`,
    `plexer ${environment.plexer ?? "none"}, handle ${environment.handle ?? "none"}, worktree ${environment.worktree ?? "none"}, branch ${environment.branch ?? "none"}`,
    `model ${tuning.model ?? "default"}, thinking ${tuning.thinking ?? "default"}`,
    ...(view.endedAt === null ? [] : [`ended ${formatTimestamp(view.endedAt)}`]),
  ];
}

function storedLines(stored: Stored): string[] {
  const process = stored.process;
  const host = process?.host;
  return [
    process === null
      ? "stored process none"
      : `stored process ${process.pid} on ${host ? `${host.name} (${host.os})` : "an unknown host"}, since ${formatTimestamp(process.since)}, ${process.liveness}`,
    `stored session token ${stored.sessionToken ?? "none"}, claimed ${stored.claimedAt === null ? "never" : formatTimestamp(stored.claimedAt)}`,
  ];
}

function sentLines(caller: CallerCredential): string[] {
  const session = caller.session;
  return [
    `sent process ${caller.pid}`,
    session === null
      ? "sent no harness marker"
      : `sent harness marker ${session.harnessId}, session id ${session.sessionId ?? "none"}, session pid ${session.pid ?? "none"}`,
    ...(caller.launch === null ? [] : [`sent launch credential ${caller.launch}`]),
  ];
}

function mismatchLines(view: AgentView, stored: Stored, caller: CallerCredential): string[] {
  const sentHarness = caller.session?.harnessId ?? OPERATOR_HARNESS_ID;
  const storedPid = stored.process?.pid;
  return [
    ...(view.harnessId === sentHarness ? [] : [`warning: the row's harness is ${view.harnessId}, but this caller is ${sentHarness}`]),
    ...(storedPid === undefined || storedPid === caller.pid ? [] : [`warning: the stored process ${storedPid} is not this caller's process ${caller.pid}`]),
  ];
}

function whoamiText(self: CallerSelf, caller: CallerCredential): string {
  const view = self.view;
  if (view === null || self.stored === null) {
    return [`You are ${callerWords(self, caller)}. orch has no row for this caller.`, ...sentLines(caller).map((line) => `  ${line}`)].join("\\n");
  }
  const details = [...rowLines(self, view), ...storedLines(self.stored), ...sentLines(caller)];
  return [
    `You are ${view.name} (${view.id}), ${callerWords(self, caller)}.`,
    ...details.map((line) => `  ${line}`),
    ...mismatchLines(view, self.stored, caller),
  ].join("\\n");
}

export async function cmdWhoami(services: Services, args: string[]): Promise<void> {
  const { flags } = parseCommand("whoami", args);
  const caller = callerCredential();
  const self = await whoAmI(services, caller);
  process.stdout.write(flags.has("--json") ? JSON.stringify({ caller, self }, null, 2) + "\\n" : whoamiText(self, caller) + "\\n");
}
```

Thus a plain shell (no row, no session marker, no launch id) prints `You are the human (operator). orch has no row for this caller.` followed by two-space-indented `sent process <process.ppid>` and `sent no harness marker`. An orch caller with a stored row prints `You are <view.name> (<view.id>), <callerWords>.`, its row/provenance/lease/environment/tuning lines, stored process and session-token lines, sent credential lines, then any mismatch warnings; exact templates are in the quoted source. With no stored row, even an orch/harness caller gets the no-row first line plus sent lines. `--json` prints pretty JSON `{ caller, self }`.

## `questions`, `result`, and `status` output

### Questions

`cmdQuestions`, fetch, and formatter source (`packages/orch/src/commands/results.ts:118-155`):

```ts
export async function cmdQuestions(services: Services, args: string[]): Promise<void> {
  const { flags } = parseCommand("questions", args);
  const options: QuestionOptions = { all: flags.has("--all"), json: flags.has("--json") };
  const self = await whoAmI(services);
  if (options.all) refuseNonOperatorOverride(self, "--all");
  await writeQuestions(services, options);
}

async function collectPendingQuestions(services: Services, all: boolean): Promise<{ pending: PendingQuestion[] }> {
  const answer = await readRpc(services, "questions", { caller: callerCredential(), all });
  return { pending: answer.questions.map((view) => ({ view })) };
}

async function writeQuestions(services: Services, { all, json }: QuestionOptions): Promise<void> {
  const { pending } = await collectPendingQuestions(services, all);
  const rows = pending.map(({ view }) => ({
    key: view.key,
    name: view.name,
    age: formatAge(view.askedAt),
    id: view.questionId,
    question: view.question,
    options: view.options,
    ts: new Date(view.askedAt).toISOString(),
    space: view.space ?? "-",
  }));
  if (writeEmptyOrJson(pending, json, "No pending questions.", rows)) return;
  const spaces = pending.map(({ view }) => view.space ?? "-");
  const showSpace = all && new Set(spaces).size > 1;
  process.stdout.write(
    pending
      .map(({ view }) => {
        const label = view.name ?? "-";
        const spaceLabel = view.space ?? "-";
        const name = showSpace ? `${spaceLabel} / ${label}` : label;
        return [`${name}  ${formatAge(view.askedAt)}\\n${view.question}`, ...view.options.map((option, index) => `  ${index + 1}. ${option.label}`)].join("\\n");
      })
      .join("\\n\\n") + "\\n"
  );
}
```

`writeEmptyOrJson` (`packages/orch/src/commands/panes.ts:44-53`) writes `[]` for empty JSON, `No pending questions.` for empty text; nonempty JSON is pretty JSON of the supplied `rows` (key, name, age, id, question, options, ts, space); nonempty text is not table-rendered. Text includes name (or `-`), age, question, then numbered option labels; space prefix appears only with `--all` when more than one distinct space is present. `formatAge` is described below. `--all` refusal occurs via `refuseNonOperatorOverride` (`commands/self.ts:35-38`).

### Result

Output helpers (`packages/orch/src/commands/results.ts:64-104`):

```ts
export function humanResult(payload: unknown): string {
  return typeof payload === "string" ? payload : resultText(payload) ?? JSON.stringify(payload);
}

function printHumanBody(entry: ResultEntry): void {
  const lookup = entry.lookup;
  if (lookup.kind === "missing") {
    process.stdout.write(`error: ${lookup.reason}\\n`);
    return;
  }
  process.stdout.write(hostLine(entry.host));
  if (lookup.source === "history") process.stdout.write("(result from run history)\\n");
  if (lookup.source === "session") process.stdout.write("(no reported result - read from the harness session)\\n");
  process.stdout.write(humanResult(lookup.payload) + "\\n");
}

function jsonEntry(entry: ResultEntry): unknown {
  return entry.lookup.kind === "found"
    ? { target: entry.target, host: entry.host, source: entry.lookup.source, result: entry.lookup.payload }
    : { target: entry.target, host: entry.host, error: entry.lookup.reason };
}

function printResults(entries: readonly ResultEntry[], json: boolean): void {
  const only = entries.length === 1 ? entries[0] : undefined;
  if (only?.lookup.kind === "missing") throw new CommandRefusal(only.lookup.reason);
  if (json) {
    process.stdout.write(JSON.stringify(entries.map(jsonEntry), null, 2) + "\\n");
  } else {
    for (const entry of entries) {
      if (entries.length > 1) process.stdout.write(`== ${entry.target}\\n`);
      printHumanBody(entry);
    }
  }
  if (entries.length > 1 && entries.some((entry) => entry.lookup.kind === "missing")) process.exitCode = 1;
}
```

`cmdResult` parses one or more positional targets, rejects none via usage error, takes `--steal`, resolves each target, then calls `printResults` (`results.ts:106-116`). A single missing result throws refusal and prints through CLI failure boundary; multi-target missing entries are rendered as per-entry errors and set exit code 1. JSON is always an array, even one target. Text multi-target entries have `== <target>` headings. `resultText` returns `.text` for record payloads with string `text`, otherwise undefined (`packages/orch/src/commands/target.ts:7-11`); `hostLine` prints linked-host attribution when needed (`commands/agent-read.ts`, `hostLine`).

### Status

Text and JSON are assembled in `packages/orch/src/commands/status/index.ts:18-67`:

```ts
async function writeCapacityStatus(services: Services, options: StatusOptions, orchId: string | null): Promise<void> {
  const settings = services.settings.currentOrNull();
  if (settings === null) throw new Error("capacity unavailable: settings.json does not exist");
  const output = await capacityLine(services, orchId, settings);
  process.stdout.write(options.json ? JSON.stringify({ capacity: output.capacity, memory: output.memory }, null, 2) + "\\n" : output.line + "\\n");
}

async function writeStatusRows(services: Services, options: StatusOptions, caller: CallerScope, orchId: string | null): Promise<void> {
  const result = await readStatusResult(services, options, caller, await resolveStatusAgent(services, options));
  if (options.json) {
    const rows = result.rows.map((row) => filterRowKeys(row, options.hide.columns));
    process.stdout.write(JSON.stringify({ names: result.names, rows }, null, 2) + "\\n");
    return;
  }
  const settings = services.settings.currentOrNull();
  const footer = settings === null ? null : (await capacityLine(services, orchId, settings)).line;
  if (shouldShowNoRows(options, result.rows, caller.id)) {
    process.stdout.write(formatNoRowsMessage({ otherLive: result.otherLive, roots: result.roots }));
  } else {
    process.stdout.write(formatStatusTable(result, { all: options.all, host: result.host, callerId: caller.id, human: options.human, columns: options.hide.columns }) + "\\n");
  }
  if (footer !== null) process.stdout.write(footer + "\\n");
}
```

`cmdStatus` first ensures/reaches daemon, registers the caller, reads self, applies `--all` operator gate; then selects capacity or rows (`status/index.ts:21-67`). `status/verb.ts:8-12` parses flags with `parseStatusOptions`; `--live` delegates to terminal UI and disallows JSON / requires TTY (`status/live.ts:91-96`). JSON rows are `{ names, rows }`, filtered by hidden column-to-record-key mapping (`status/options.ts:142-177`); hidden states affect row selection. Status result normalization/scoping and host-column decision are in `status/fetch.ts:25-114`; filtering keeps current rows and sorts caller first (`status/options.ts:72-85`).

The table helper calls and decisions (`packages/orch/src/commands/status/table.ts:18-230`): `formatStatusTable` → `tableFlags` → `renderStatusTable` → shared `renderTable` (`table.ts:3-13`). `tableFlags` decides optional SPACE (only `--all` and multiple spaces), OWNER (more than one owner label among other rows), and BRANCH (any branch). `tableColumns` defines headers and fixed caps (human and standard layouts). Host name cap is infinite so it is never truncated (`HOST_CAP`, `status/table.ts:17-18`). Cells are truncated explicitly (cwd 30, worktree 24, branch 20, task 40, last 50; human table uses cwd 30/worktree 24/branch 20); cell renderer further truncates to computed column width. Provenance line adds host/cwd and creation age, with offline/end reason. Exited rows and provenance are dimmed only when `process.stdout.isTTY` (`status/options.ts:13`, `status/table.ts:155-166`); owner no-driver label is dimmed on TTY (`table.ts:30-35`). JSON output is not colored or table-formatted.

Shared width / truncation implementation (`packages/orch/src/table.ts:3-13`):

```ts
export function renderTable(headers: string[], rows: string[][], caps: number[]): string {
  const widths = headers.map((header, index) => Math.min(
    Math.max(header.length, ...rows.map((row) => (row[index] ?? "").length)),
    caps[index] ?? Infinity,
  ));
  const format = (cells: string[]) => cells
    .map((cell, index) => truncate(cell, widths[index]!).padEnd(widths[index]!))
    .join("  ")
    .replace(/\\s+$/, "");
  return [format(headers), widths.map((width) => "-".repeat(width)).join("  ").replace(/\\s+$/, ""), ...rows.map(format)].join("\\n");
}
```

Widths use maximum header/cell JS string length, capped per column; missing caps mean infinity. No terminal-width query is made. `truncate` preserves strings within limit; otherwise returns at most `max` characters, using `...` when max exceeds three (`packages/orch/src/text.ts:18-25`). `formatAge` uses current time and returns seconds/minutes/hours/days (`packages/orch/src/format.ts:18-27`); `formatTimestamp` is ISO text to seconds by default (`format.ts:4-10`).

## CLI flags and usage errors

The executable CLI entry is `runCommand(argv)` in `packages/orch/src/commands/index.ts:201-247`; it takes first argv word as verb and rest as args, special-cases top-level/global help, runs command handlers, and sends asynchronous failures to `reportCommandFailure` (logs, prints error text, sets exit code 1; lines 129-137). `commands/registry.ts:559-563` exposes `parseCommand(name,args)` and calls `parseInvocation(spec,args,GLOBAL_FLAGS)`; global flags are declared at `registry.ts:54-59` (`--help/-h`, `--json`, `--stale-ok`).

`parseInvocation` → `parseAt` (`packages/orch/src/cli/parse.ts:99-117`) routes a leading recognized subcommand, then reads command-declared plus global flags. `readFlags` (`parse.ts:70-97`) recognizes `--name=value`, values from the following argv token, repeated many-valued flags, positionals, and unknown flags (usage refusal unless the spec enables open flags). `takeValue` / `recordDeclared` produce usage errors for missing values, values on no-value flags, or duplicate one-value flags (`parse.ts:25-54`). Usage text comes from `usageError` (`packages/orch/src/cli/usage.ts:45-48`): `usage: <spec-derived synopsis and unnamed declared flags>`, optionally preceded by its reason. `result` with no targets explicitly raises this error (`results.ts:110-112`).

## Exit codes for the four verbs

- `whoami`: success leaves default exit code 0; refusal / daemon failure reaches CLI failure boundary and sets 1 (`commands/index.ts:129-133`). It uses `readRpc`/`ensureDaemon`, which starts orchd if absent; if start/reach fails, it is a command failure, not a special success (`commands/daemon.ts:77-105`; `daemon/client/reach.ts:153-177`).
- `questions`: same 0 on success, 1 on refusal/failure via boundary (`commands/index.ts:129-133`). It also reads via `readRpc`; absent daemon is automatically started when possible (`daemon/client/reach.ts:153-177`).
- `status`: success 0. `resolveCaller` uses `ensureDaemonOrWarn`, then `registerCaller`; absent daemon is started if possible and a failure is warned before later operations may fail (`status/index.ts:25-30`; `reach.ts:181-190`). A refusal/error sets 1 at CLI boundary. Daemon unavailable after failed start produces nonzero command failure when a required RPC cannot proceed. Capacity mode reads capacity, so a stopped/unavailable daemon is not a successful report.
- `result`: success 0; one missing result throws refusal and boundary sets 1; multiple results with any missing entry explicitly set 1 after printing (`results.ts:92-103`). Daemon absent is auto-started when possible, otherwise failed RPC/refusal sets 1 (`commands/daemon.ts:77-105`; `reach.ts:153-177`).
