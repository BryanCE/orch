# L5 — Store readers of slice 1 and store seeding

## Readers and return shapes

### Agent view

`agentView(orchDir, agentId): AgentView | null` (`packages/orch/src/store/agent-view.ts:341`):
```ts
export function agentView(orchDir: OrchDir, agentId: string): AgentView | null {
  return heldFleet(orchDir).views.get(agentId) ?? null;
}
```
`agentViews(orchDir): AgentView[]` (`agent-view.ts:345`):
```ts
export function agentViews(orchDir: OrchDir): AgentView[] {
  return [...heldFleet(orchDir).views.values()];
}
```
`agentViewIndex(orchDir): ReadonlyMap<string, AgentView>` (`agent-view.ts:349`):
```ts
export function agentViewIndex(orchDir: OrchDir): ReadonlyMap<string, AgentView> {
  return heldFleet(orchDir).views;
}
```
`liveAgentViews(orchDir): AgentView[]` (`agent-view.ts:353`):
```ts
export function liveAgentViews(orchDir: OrchDir): AgentView[] {
  return agentViews(orchDir).filter((view) => view.endedAt === null);
}
```
`liveViews(index): Map<string, AgentView>` (`agent-view.ts:357`):
```ts
export function liveViews(index: ReadonlyMap<string, AgentView>): Map<string, AgentView> {
  const live = new Map<string, AgentView>();
  for (const [id, view] of index) if (view.endedAt === null) live.set(id, view);
  return live;
}
```
Result `AgentView` (`packages/orch/src/protocol/shapes/fleet.ts:46-66`): `id:string`, `name:string`, `label:string|null`, `harnessId:string`, `createdAt:number`, `kind:CallerKind` (enum values from `src/protocol/enums.ts`), `spawnedBy:string|null`, `spawnedByName:string|null`, `rootAgentId:string`, `heldBy:AgentHolder|null`, `environment:AgentEnvironment`, `tuning:AgentTuning`, `form:FormId|null`, `endedAt:number|null`. `AgentHolder` (`fleet.ts:20-24`): `{orchId:string,since:number}`. `AgentEnvironment` (`fleet.ts:8-18`): `{plexer:string|null,handle:string|null,space:string|null,worktree:string|null,branch:string|null,worktreeBase:string|null,worktreeProvider:string|null,host:HostIdentity,cwd:string}`; `HostIdentity` (`protocol/shapes/host.ts`, `HOST_IDENTITY`) is `{id:HostId,name:string,os:HostOs}`. `AgentTuning` (`fleet.ts:27-31`): `{model:string|null,thinking:string|null}`.

Agent-view joins / composition (`agent-view.ts:123-243`): hub rows come from `agents`; endings from `agent_endings`; holders from open `agent_leases`; location from open `agent_hosts` inner-joined to `hosts`; axes from `agent_plexers`, open `agent_handles`, open `agent_spaces`, and `agent_worktrees`; tuning from open `agent_tunings`; form from open `agent_forms`. `spawnerNames` looks up `agents.name` for `spawnedBy` not included in loaded hubs. Derived fields in `composeView` (`agent-view.ts:233-243`): `spawnedByName = null` if no spawner, else names map or null; `heldBy = holders.get(id) ?? null`; `environment = composeEnvironment`; `tuning = tunings.get(id) ?? NO_TUNING`; `form = forms.get(id) ?? null`; `endedAt = endings.get(id) ?? null`. Environment axis values are map values or null; host/cwd are obtained from the required open `agent_hosts` + `hosts` join; invalid host OS throws (`agent-view.ts:119-140`). Hubs are ordered by `createdAt`, then id (`agent-view.ts:174-177`).

### Live processes

`currentProcess(orchDir, agent): StoredProcess | undefined` (`packages/orch/src/store/interval-rows.ts:183`):
```ts
export function currentProcess(orchDir: OrchDir, agent: HereAgent): StoredProcess | undefined {
  return openProcesses(orchDir, agent.id).get(agent.id);
}
```
`callerProcess(orchDir, agentId): StoredProcess | undefined` (`interval-rows.ts:190`):
```ts
export function callerProcess(orchDir: OrchDir, agentId: string): StoredProcess | undefined {
  return openProcesses(orchDir, agentId).get(agentId);
}
```
`currentProcesses(orchDir): Map<string, StoredProcess>` (`interval-rows.ts:195`):
```ts
export function currentProcesses(orchDir: OrchDir): Map<string, StoredProcess> {
  return openProcesses(orchDir);
}
```
All three use `openProcesses` (`interval-rows.ts:170-180`), selecting open `agent_processes` inner-joined with the agent's open `agent_hosts`; the map key is agent id. `StoredProcess` (`interval-rows.ts:25`) is `HostedProcess & {since:number}`. `HostedProcess` is `{host:HostId,pid:number,startToken:string|null}` (`protocol/shapes/caller.ts:33-36`); `HostId` is a string brand/type. The helper's selected process fields are `{host,pid,startToken,since}`.

### Outbox

All exported outbox readers in `packages/orch/src/store/outbox-rows.ts`:
```ts
export function selectPendingOutbox(directory: OrchDir, now: number): OutboxMessage[] {
  return orm(directory).select().from(outbox)
    .where(and(inArray(outbox.state, [...OPEN_OUTBOX_STATES]), lte(outbox.nextAttemptAt, now)))
    .orderBy(asc(outbox.createdAt)).all().map(toMessage);
}
export function selectOpenOutboxForTarget(directory: OrchDir, target: string): OutboxMessage[] {
  return orm(directory).select().from(outbox)
    .where(and(eq(outbox.target, target), inArray(outbox.state, [...OPEN_OUTBOX_STATES])))
    .orderBy(asc(outbox.createdAt)).all().map(toMessage);
}
export function selectOutboxByIdPrefix(directory: OrchDir, prefix: string): OutboxMessage[] {
  return orm(directory).select().from(outbox)
    .where(sql`substr(${outbox.id}, 1, ${prefix.length}) = ${prefix}`)
    .all().map(toMessage);
}
export function selectOpenOutboxTargets(directory: OrchDir): string[] {
  return orm(directory).selectDistinct({ target: outbox.target }).from(outbox)
    .where(inArray(outbox.state, [...OPEN_OUTBOX_STATES])).all().map((row) => row.target);
}
export function selectOutboxMessage(directory: OrchDir, id: string): OutboxMessage | undefined {
  const row = orm(directory).select().from(outbox).where(eq(outbox.id, id)).limit(1).get();
  return row === undefined ? undefined : toMessage(row);
}
export function outboxMessageState(directory: OrchDir, id: string): OutboxState | undefined {
  const row = orm(directory).select({ state: outbox.state }).from(outbox).where(eq(outbox.id, id)).limit(1).get();
  if (row === undefined) return undefined;
  if (!isOutboxState(row.state)) throw new Error(`invalid outbox state ${JSON.stringify(row.state)}`);
  return row.state;
}
export function outboxMessageUnsent(directory: OrchDir, id: string): boolean {
  return orm(directory).select({ id: outbox.id }).from(outbox)
    .where(and(eq(outbox.id, id), eq(outbox.state, "pending"))).limit(1).get() !== undefined;
}
export function outboxMessageOpen(directory: OrchDir, id: string): boolean {
  return orm(directory).select({ id: outbox.id }).from(outbox)
    .where(and(eq(outbox.id, id), openStateCondition())).limit(1).get() !== undefined;
}
```
Locations: `outbox-rows.ts:58,67,76,84,92,97,105,111`. `OutboxMessage` (`src/types/store.ts:155-163`) fields: `id:string,target:string,payload:OutboxPayload,state:OutboxState,attempts:number,createdAt:number,nextAttemptAt:number`; state union is `pending|awaiting|delivered|undeliverable` (`store.ts:153`). `OutboxPayload` is the discriminated union (`src/protocol/bridge.ts:30-31`) of: dispatch `{action:"dispatch",text:string}`; message `{action:"message",from:string,sender:string,text:string}`; answer `{action:"answer",text:string,questionId:string,optionId:string|null}`; model `{action:"model",model:string}`; abort `{action:"abort"}`. `toMessage` parses JSON, validates the payload and state, converts attempts/nextAttemptAt to numbers, and throws on invalid data (`outbox-rows.ts:24-43`).

### Leases

All exported lease readers (`packages/orch/src/store/lease-rows.ts`):
```ts
export function openLeaseId(orchDir: OrchDir, agentId: string): number | null {
  return openLease(orchDir, agentId)?.id ?? null;
}
export function currentLease(orchDir: OrchDir, agentId: string): Lease | null {
  const row = openLease(orchDir, agentId);
  return row ? toLease(row) : null;
}
export function holdsLease(orchDir: OrchDir, agentId: string, holder: string): boolean {
  return currentLease(orchDir, agentId)?.orchId === holder;
}
export function leaseHistory(orchDir: OrchDir, agentId: string): Lease[] {
  return orm(orchDir).select().from(agentLeases)
    .where(eq(agentLeases.agentId, agentId)).orderBy(asc(agentLeases.id)).all().map(toLease);
}
export function leasesByOrch(orchDir: OrchDir, orchId: string): Lease[] {
  return orm(orchDir).select().from(agentLeases)
    .where(and(eq(agentLeases.orchId, orchId), isNull(agentLeases.until)))
    .orderBy(asc(agentLeases.id)).all().map(toLease);
}
```
Locations `lease-rows.ts:38,97,103,109,114`. `Lease` (`src/types/store.ts:215-222`): `{id:number,agentId:string,orchId:string,since:number,until:number|null,releaseReason:LeaseReleaseReason|null}`, reason union `released|handoff|adopted|expired`. `currentLease` and open id select the single open lease (`lease-rows.ts:24-27`); invalid reason throws in `toLease` (`lease-rows.ts:16-18`).

### Questions

All exported question readers (`packages/orch/src/store/question-rows.ts`):
```ts
export function questionById(directory: OrchDir, id: string): QuestionRow | undefined {
  return orm(directory).select().from(questions).where(eq(questions.id, id)).limit(1).get();
}
export function pendingQuestion(directory: OrchDir, agentId: string): QuestionRow | undefined {
  return orm(directory).select().from(questions)
    .where(and(eq(questions.agentId, agentId), isNull(questions.answeredAt)))
    .orderBy(asc(questions.askedAt), asc(questions.id)).limit(1).get();
}
export function pendingQuestions(directory: OrchDir): (QuestionRow & { options: QuestionOption[] })[] {
  const rows = orm(directory).select().from(questions)
    .leftJoin(questionOptions, eq(questionOptions.questionId, questions.id))
    .where(isNull(questions.answeredAt))
    .orderBy(asc(questions.askedAt), asc(questions.id), asc(questionOptions.position)).all();
  const pending = new Map<string, QuestionRow & { options: QuestionOption[] }>();
  for (const { questions: question, question_options: option } of rows) {
    let row = pending.get(question.id);
    if (row === undefined) { row = { ...question, options: [] }; pending.set(question.id, row); }
    const parsed = option === null ? undefined : optionOf(option);
    if (parsed !== undefined) row.options.push(parsed);
  }
  return [...pending.values()];
}
export function questionOptionsOf(directory: OrchDir, questionId: string): QuestionOption[] {
  return orm(directory).select().from(questionOptions)
    .where(eq(questionOptions.questionId, questionId)).orderBy(asc(questionOptions.position)).all()
    .flatMap((row) => { const option = optionOf(row); return option === undefined ? [] : [option]; });
}
```
Locations `question-rows.ts:66,71,80,100`. `QuestionRow = typeof questions.$inferSelect` (`question-rows.ts:8`), fields from `db/schema.ts:49-58`: `id:string,agentId:string,question:string,askedAt:number,answeredAt:number|null,answer:string|null`. Extended result adds `options:QuestionOption[]`; `QuestionOption` (`src/protocol/bridge.ts:4-9`) is `{id:string,label:string,kind:QuestionOptionKind}`. Invalid stored option rows are omitted (`question-rows.ts:10-12,106-110`).

### Agent status

```ts
export function selectAgentStatus(orchDir: OrchDir, agentId: string): AgentStatusRow | undefined {
  return orm(orchDir).select().from(agentStatus).where(eq(agentStatus.agentId, agentId)).get();
}
export function selectAgentStatuses(orchDir: OrchDir): AgentStatusRow[] {
  return orm(orchDir).select().from(agentStatus).orderBy(asc(agentStatus.agentId)).all();
}
```
Locations `packages/orch/src/store/status-rows.ts:9,13`. `AgentStatusRow` (`src/protocol/shapes/fleet.ts:32-44`) fields: `agentId:string,state:string,lastError:string|null,modelProvider:string|null,modelId:string|null,thinking:string|null,task:string|null,dispatchId:string|null,lastText:string|null,currentFile:string|null,filesTouched:string|null,tokensIn:number|null,tokensOut:number|null,cacheRead:number|null,cacheWrite:number|null,cost:number|null,contextTokens:number|null,contextPercent:number|null,turns:number|null,sessionPath:string|null,sessionId:string|null,project:string|null,extensionHash:string|null,startedAt:number|null,finishedAt:number|null,updatedAt:number,blockedMessage:string|null`.

### Runs

All exported run readers (`packages/orch/src/store/run-rows.ts`):
```ts
export function selectRuns(directory: OrchDir, filter: { agentKey?: string; limit?: number } = {}): RunRecord[] {
  const query = orm(directory).select().from(runs)
    .where(filter.agentKey === undefined ? undefined : eq(runs.agentKey, filter.agentKey))
    .orderBy(desc(runs.startedAt));
  const rows = filter.limit === undefined ? query.all() : query.limit(filter.limit).all();
  return rows.map(rowToRun);
}
export function latestResultTexts(directory: OrchDir): Map<string, string> {
  const rows = orm(directory).select({ agentKey: runs.agentKey, result: runs.result, startedAt: max(runs.startedAt) })
    .from(runs).where(isNotNull(runs.result)).groupBy(runs.agentKey).all();
  const texts = new Map<string, string>();
  for (const row of rows) {
    if (row.result === null) continue;
    const result: unknown = JSON.parse(row.result);
    if (typeof result === "string") texts.set(row.agentKey, result);
  }
  return texts;
}
export function settledDispatchIds(directory: OrchDir): Set<string> {
  return new Set(orm(directory).select({ dispatchId: runs.dispatchId }).from(runs)
    .where(isNotNull(runs.result)).all().map((row) => row.dispatchId));
}
export function selectRun(directory: OrchDir, dispatchId: string): RunRecord | undefined {
  const row = orm(directory).select().from(runs).where(eq(runs.dispatchId, dispatchId)).limit(1).all()[0];
  return row === undefined ? undefined : rowToRun(row);
}
```
Locations `run-rows.ts:75,85,99,105`. `RunRecord` (`src/protocol/shapes/fleet.ts:119-138`): required `dispatchId:string,agentKey:string,state:string,startedAt:number`; optional `adapter:string,model:string,space:string,task:string,finishedAt:number,tokensIn:number,tokensOut:number,cacheRead:number,cacheWrite:number,cost:number,turns:number,result:JSON_VALUE,lastError:string`. `rowToRun` decodes JSON result, validates non-null result with JSON_VALUE, and omits null-valued optional columns (`run-rows.ts:17-34`). `latestResultTexts` yields only string results; `settledDispatchIds` includes rows whose result column is non-null.

## Writers for the tables read above

`agents`: `insertAgent(orchDir,input:AgentInput): AgentRow` (`src/store/agent-rows.ts:45`); `claimAgent(orchDir,id,sessionToken,now): ClaimResult` (`agent-rows.ts:70`); `reclaimAgent(orchDir,id): void` (`agent-rows.ts:99`); `setHarness(orchDir,id,harnessId,now): void` (`agent-rows.ts:104`); `endAgent(orchDir,agentId,endedAt,closedBy): void` (`agent-rows.ts:111`); `renameAgent(orchDir,agentId,name): boolean` (`agent-rows.ts:206`); session row creation/update is `getOrCreateSessionAgent(orchDir,input): SessionAgentIdentity & {repointed:boolean;agent:SessionAgentIdentity}` (`agent-rows.ts:321`).
`agent_hosts`: `insertAgent` (opens first location, `agent-rows.ts:64-65`); `relocateIn(db,agentId,now,host,cwd): void` (`interval-rows.ts:53`); `openLocationIn(db,agentId,since,host,cwd): void` (`interval-rows.ts:46`).
`agent_processes`: `recordCallerProcessIn(db,agentId,now,process): void` (`interval-rows.ts:88`), called from `recordProcess(orchDir,agent,now,values): void` (`interval-rows.ts:98`) and `getOrCreateSessionAgent` (`agent-rows.ts:367`); `endProcess(orchDir,agent,now): void` closes the interval (`interval-rows.ts:103`).
`agent_leases`: `acquireLease(orchDir,agentId,orchId,since?): number` (`lease-rows.ts:42`); `releaseLease(orchDir,agentId,orchId,until?,fence?): void` (`:69`); `expireLease(orchDir,agentId,until?): void` (`:74`); `handoffLease(orchDir,agentId,from,to,since?,fence?): number` (`:79`); `adoptLease(orchDir,agentId,orchId,since?): number` (`:88`).
Outbox table: `insertOutboxMessage(directory,message): void` (`outbox-rows.ts:45`); state/change writers `markOutboxAwaiting(directory,id):void` (`:122`), `markOutboxDelivered(directory,id):void` (`:127`), `markOutboxUndeliverable(directory,id):void` (`:132`), `closeOutboxForTarget(directory,target):number` (`:138`), `bumpOutboxAttempt(directory,id,nextAttemptAt):void` (`:143`).
Questions table/options: `recordQuestion(directory,input):void` (`question-rows.ts:14`); `dropQuestion(directory,id,at):void` (`:49`); `settleQuestion(directory,input):boolean` (`:54`).
Agent status: `mergeAgentStatus(orchDir,agentId,previous,patch,now):AgentStatusRow` (`status-rows.ts:22`); it queues an insert/upsert.
Runs: `upsertRun(directory,run):void` (`run-rows.ts:64`), queued insert/upsert.

## Store creation, seeding, cleanup

`packages/orch/scripts/laws/topics/close.ts:1-93` complete source:
```ts
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { callerAuthority, refuseClose, sweeps } from "../../../src/policy/close-authority.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { acquireLease, releaseLease } from "../../../src/store/lease-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { CloseAuthority } from "../../../src/types/policy.ts";
import { removeTempDir, tempOrchDir } from "../../../test/helpers/tempdir.ts";
import { bendBool, bendDef, bendList, bendNat, type FactsFile } from "../bend.ts";
const HARNESS = "pi";
const SPAWNED_BY: readonly (number | null)[] = [null, 0, 1, null, 3, null];
const OPEN_LEASES: ReadonlyMap<number, number> = new Map([[5, 1]]);
const RELEASED_LEASES: ReadonlyMap<number, number> = new Map([[4, 2]]);
function idOf(agent: number): string { return `agent-${agent}`; }
function up(agent: number | undefined | null): string {
  return agent === undefined || agent === null ? "Close.UpNone{}" : `Close.UpBy{${bendNat(agent)}}`;
}
function ups(items: readonly string[]): string {
  return items.reduceRight((tail, head) => `Close.UpsCon{${head}, ${tail}}`, "Close.UpsEnd{}");
}
function seed(dir: OrchDir): void {
  ensureHarness(dir, HARNESS, HARNESS, 1);
  SPAWNED_BY.forEach((spawner, agent) => {
    insertAgent(dir, {
      host: hostIdentity(), id: idOf(agent), spawnedBy: spawner === null ? null : idOf(spawner),
      harnessId: HARNESS, cwd: process.cwd(), name: idOf(agent), createdAt: agent + 1,
    });
  });
  for (const [agent, holder] of RELEASED_LEASES) {
    acquireLease(dir, idOf(agent), idOf(holder), 10);
    releaseLease(dir, idOf(agent), idOf(holder), 11);
  }
  for (const [agent, holder] of OPEN_LEASES) acquireLease(dir, idOf(agent), idOf(holder), 12);
}
function authorityOf(caller: number | null): CloseAuthority {
  const authority = caller === null ? callerAuthority("operator", null) : callerAuthority("agent", { id: idOf(caller) });
  if (authority === null) throw new Error(`agent ${caller} has no close authority`);
  return authority;
}
export function facts(): FactsFile {
  const dir = tempOrchDir("orch-laws-close-");
  try {
    seed(dir);
    const agents = SPAWNED_BY.map((_, agent) => agent);
    const closers = [null, ...agents];
    const closeRows = closers.flatMap((caller) => agents.map((target) => {
      const closer = caller === null ? "Close.CloserHuman{}" : `Close.CloserAgent{${bendNat(caller)}}`;
      const refused = refuseClose(dir, authorityOf(caller), idOf(target)) !== null;
      return `Close.CloseRow{${closer}, ${bendNat(target)}, ${bendBool(refused)}}`;
    }));
    const sweepRows = agents.flatMap((caller) => agents.map((target) =>
      `Close.SweepRow{${bendNat(caller)}, ${bendNat(target)}, ${bendBool(sweeps(dir, idOf(caller), idOf(target)))}`));
    return { topic: "Close", defs: [
      bendDef("Who spawned each agent of the fixture.", "close_tree", "Close.Ups", ups(SPAWNED_BY.map(up))),
      bendDef("Who holds each agent's open lease.", "close_leases", "Close.Ups", ups(agents.map((agent) => up(OPEN_LEASES.get(agent))))),
      bendDef("The human and every agent closing every agent, and whether refuseClose refused.", "close_rows", "List<Close.CloseRow>", bendList(closeRows)),
      bendDef("Every agent's `close --all` over every agent, and whether sweeps took it.", "sweep_rows", "List<Close.SweepRow>", bendList(sweepRows)),
    ]};
  } finally { removeTempDir(dir); }
}
```

`packages/orch/scripts/laws/topics/callers.ts:1-128` complete source:
```ts
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { OPERATOR_HARNESS_ID } from "../../../src/identity/operator.ts";
import { callerKindOf, type CallerKind } from "../../../src/policy/caller.ts";
import { processStartToken } from "../../../src/process-identity.ts";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import { mintAgentId } from "../../../src/shared/agent-id.ts";
import { claimAgent, endAgent, ensureHarness, getOrCreateSessionAgent, insertAgent } from "../../../src/store/agent-rows.ts";
import { recordProcess } from "../../../src/store/interval-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { CallerCredential } from "../../../src/protocol/shapes/caller.ts";
import { removeTempDir, tempOrchDir } from "../../../test/helpers/tempdir.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";
const LAUNCHES = ["none", "claimed", "unclaimed", "unknown"] as const;
type Launch = (typeof LAUNCHES)[number];
const SESSIONS = ["none", "own", "other"] as const;
type Session = (typeof SESSIONS)[number];
const PROCESSES = ["operator", "session", "agent", "none"] as const;
type ProcessRow = (typeof PROCESSES)[number];
const LAUNCH_TERMS: Record<Launch, string> = {
  none: "Callers.LaunchNone{}", claimed: "Callers.LaunchClaimed{}", unclaimed: "Callers.LaunchUnclaimed{}", unknown: "Callers.LaunchUnknown{}",
};
const SESSION_TERMS: Record<Session, string> = { none: "Callers.SessionNone{}", own: "Callers.SessionOwn{}", other: "Callers.SessionOther{}" };
const PROCESS_TERMS: Record<ProcessRow, string> = {
  operator: "Callers.ProcOperator{}", session: "Callers.ProcSession{}", agent: "Callers.ProcAgent{}", none: "Callers.ProcNone{}",
};
const KIND_TERMS: Record<CallerKind, string> = { operator: "Callers.KindOperator{}", session: "Callers.KindSession{}", agent: "Callers.KindAgent{}" };
const HARNESS = "pi";
const OWN_TOKEN = "own";
const OTHER_TOKEN = "other";
const PROCESS_TOKEN = "process";
interface Seeded { readonly dir: OrchDir; readonly claimed: string; readonly unclaimed: string; }
function startToken(): string {
  const token = processStartToken(process.pid);
  if (token === undefined) throw new Error(`no start token for pid ${process.pid}`);
  return token;
}
function fileProcess(dir: OrchDir, shape: ProcessRow): void {
  const now = Date.now();
  const caller = { pid: process.pid, startToken: startToken(), cwd: process.cwd(), host: hostIdentity(), now };
  if (shape === "operator") getOrCreateSessionAgent(dir, { ...caller, sessionToken: null, harnessId: OPERATOR_HARNESS_ID, label: "operator" });
  if (shape === "session") getOrCreateSessionAgent(dir, { ...caller, sessionToken: PROCESS_TOKEN, harnessId: HARNESS, label: "session" });
  if (shape === "agent") {
    const id = mintAgentId();
    insertAgent(dir, { host: hostIdentity(), id, harnessId: HARNESS, cwd: process.cwd(), name: "agent", createdAt: now });
    const here = hereAgentIfAny(dir, id);
    if (here === null) throw new Error(`agent ${id} does not run here`);
    recordProcess(dir, here, now, { pid: process.pid, startToken: startToken() });
  }
}
function seed(shape: ProcessRow): Seeded {
  const dir = tempOrchDir("orch-laws-callers-");
  const now = Date.now();
  ensureHarness(dir, HARNESS, HARNESS, now);
  const claimed = mintAgentId();
  const unclaimed = mintAgentId();
  insertAgent(dir, { host: hostIdentity(), id: claimed, harnessId: HARNESS, cwd: process.cwd(), name: "claimed", createdAt: now });
  insertAgent(dir, { host: hostIdentity(), id: unclaimed, harnessId: HARNESS, cwd: process.cwd(), name: "unclaimed", createdAt: now });
  if (claimAgent(dir, claimed, OWN_TOKEN, now).kind !== "stamped") throw new Error("the claim was refused");
  fileProcess(dir, shape);
  return { dir, claimed, unclaimed };
}
function credential(seeded: Seeded, launch: Launch, session: Session): CallerCredential {
  const ids: Record<Launch, string | null> = { none: null, claimed: seeded.claimed, unclaimed: seeded.unclaimed, unknown: mintAgentId() };
  const tokens: Record<Session, string | null> = { none: null, own: OWN_TOKEN, other: OTHER_TOKEN };
  const token = tokens[session];
  return { launch: ids[launch], session: token === null ? null : { harnessId: HARNESS, sessionId: token, pid: null }, pid: process.pid };
}
function rowsFrom(shape: ProcessRow): string[] {
  const seeded = seed(shape);
  try {
    return LAUNCHES.flatMap((launch) => SESSIONS.map((session) => {
      const kind = callerKindOf(seeded.dir, credential(seeded, launch, session));
      return `Callers.CallerRow{${[LAUNCH_TERMS[launch], SESSION_TERMS[session], PROCESS_TERMS[shape], KIND_TERMS[kind]].join(", ")}}`;
    }));
  } finally { removeTempDir(seeded.dir); }
}
const PRIORS = ["none", "live", "ended"] as const;
type Prior = (typeof PRIORS)[number];
const PRIOR_TERMS: Record<Prior, string> = { none: "Callers.PriorNone{}", live: "Callers.PriorLive{}", ended: "Callers.PriorEnded{}" };
function registration(prior: Prior): string {
  const dir = tempOrchDir("orch-laws-register-");
  try {
    const caller = { pid: process.pid, startToken: startToken(), cwd: process.cwd(), host: hostIdentity(), sessionToken: PROCESS_TOKEN, harnessId: HARNESS, label: "session" };
    const register = () => getOrCreateSessionAgent(dir, { ...caller, now: Date.now() }).id;
    const before = prior === "none" ? null : register();
    if (prior === "ended" && before !== null) endAgent(dir, before, Date.now(), null);
    let outcome: string;
    try { outcome = register() === before ? "Callers.RegReused{}" : "Callers.RegNew{}"; }
    catch { outcome = "Callers.RegFailed{}"; }
    return `Callers.RegisterRow{${PRIOR_TERMS[prior]}, ${outcome}}`;
  } finally { removeTempDir(dir); }
}
export function facts(): FactsFile {
  const byShape = new Map(PROCESSES.map((shape) => [shape, rowsFrom(shape)]));
  const rows = LAUNCHES.flatMap((launch, l) => SESSIONS.flatMap((session, s) => PROCESSES.map((shape) => {
    const row = byShape.get(shape)?.[l * SESSIONS.length + s];
    if (row === undefined) throw new Error(`no row for ${launch}, ${session}, ${shape}`);
    return row;
  })));
  return { topic: "Callers", defs: [
    bendDef("Every credential shape, and the kind callerKindOf gives it.", "caller_rows", "List<Callers.CallerRow>", bendList(rows)),
    bendDef("A session registering under a token the store already holds, from every prior state.", "register_rows", "List<Callers.RegisterRow>", bendList(PRIORS.map(registration))),
  ]};
}
```

Test helper functions invoked by the scripts: `tempOrchDir(prefix):OrchDir` (`packages/orch/test/helpers/tempdir.ts:15`) returns `orchDirAt(mkdtempSync(join(tmpdir(),prefix)))`. `removeTempDir(dir)` (`tempdir.ts:40`) runs `flushPresenceHistory()`, `closeAllStores()`, `killTempDirDaemon(dir)`, then recursive forced `rmSync`, adding failures to `undeleted`. `killTempDirDaemon` (`tempdir.ts:31`) obtains `provenDaemonPid(orchDirAt(dir))`, skips undefined/current pid, otherwise attempts SIGTERM. `sweepTempDirs` (`tempdir.ts:51`) retries deferred removals on process exit. `close.ts` uses actual writers `ensureHarness`, `insertAgent`, `acquireLease`, `releaseLease`; `callers.ts` uses `ensureHarness`, `insertAgent`, `claimAgent`, `getOrCreateSessionAgent`, `recordProcess`, `endAgent`.

## Opening, closing, and flushing

Scripts obtain the `OrchDir` via `tempOrchDir`; the first actual ORM access (`ensureHarness` / writers) opens the store through `orm` (`packages/orch/src/store/connection.ts:326`). `orm` first calls `drainWrites(orchDir)`, then `rawOrm(orchDir)`. `queueWrite` (`connection.ts:269`) enqueues work and schedules `setImmediate` unless inside a transaction, where the write runs immediately. `drainWrites` (`connection.ts:310`) snapshots and clears the queue, commits the batch via `withTransaction`, then retries individual writes on batch failure. Every `orm()` query flushes pending writes synchronously before it reads. `closeAllStores()` (`connection.ts:380`) drains queued writes for every directory, checkpoints WAL, changes journal mode to DELETE, closes connections, clears queues and memoized readers. The scripts invoke this through `removeTempDir` before removing temp files.
