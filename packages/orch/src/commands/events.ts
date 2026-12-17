import { scopeToSpace, spaceOfIn } from "../shared/space.ts";
import { EXIT_CODES } from "../protocol/cli.ts";
import { agentInMineScope, agentInScope, resolveCallerScopeOf } from "../policy/scope.ts";
import { isAgentId } from "../shared/agent-id.ts";
import { rpcCall, subscribeEvents } from "../daemon/client/rpc.ts";
import type { StreamVerb } from "../protocol/enums.ts";
import { callerCredential } from "../identity/credential.ts";
import { ensureDaemon } from "../daemon/client/reach.ts";
import { NOTIFY_EVENT } from "../protocol/notify.ts";
import type { EventLogPlace } from "../protocol/event-log-place.ts";
import { inWatcherScope, onMonitor, renderEventLine } from "../notify/monitor.ts";

import { die } from "./target.ts";
import { readRpc } from "./daemon.ts";
import { parseCommand } from "./registry.ts";
import { usageError } from "../cli/usage.ts";
import type { Invocation } from "../cli/spec.ts";
import { readNameList } from "./status/options.ts";
import { whoAmI, refuseNonOperatorOverride } from "./self.ts";
import { readFleet } from "./fleet.ts";
import { resolveEntity } from "./resolve.ts";
import type { DaemonClient, Services } from "../types/services.ts";
import type { NotifyEvent } from "../protocol/notify.ts";
import type { CallerScopeChoice, ResolvedCallerScope } from "../types/policy.ts";
import type { PendingQuestionView } from "../protocol/shapes/fleet.ts";
import type { AgentView } from "../protocol/shapes/fleet.ts";
import { isAgentState } from "../agent-state.ts";

export interface EventsTransport {
  /** Settles when the stream is finished: `--once` matched, or close() was called. */
  readonly done: Promise<void>;
  close(): void | Promise<void>;
}

function looksLikePaneKey(key: string): boolean {
  return isAgentId(key);
}

export interface EventsOptions {
  json: boolean;
  sinceSeq: number | undefined;
  once: boolean;
  scope: CallerScopeChoice;
  /** `--only`: the states kept, or null for every state — which is the default. */
  only: ReadonlySet<string> | null;
  /** `--hide`: the states dropped, or null for none. */
  hide: ReadonlySet<string> | null;
  targets: string[];
}

export interface EventsContext {
  options: EventsOptions;
  accepts: (event: NotifyEvent) => boolean;
  emit: (event: NotifyEvent, streamSeq: number) => boolean;
}

/** Whether one streamed event belongs on this caller's stream. */
export function eventAcceptor(options: EventsOptions, items: ReadonlySet<string>, scope: ResolvedCallerScope, callerSpace: string | null): EventsContext["accepts"] {
  return (event) => {
    if (!options.targets.length) return inWatcherScope(event, scope, callerSpace);
    const key = event.key;
    const type = event.type;
    // A message event is keyed by its RECIPIENT, so mail a worker sent this session
    // carries this session's own key. That is the only event of its own a session
    // watches: its own transitions are what it is doing, not what it owns.
    if (key === scope.address) return type === "message";
    if (!items.has(key)) return false;
    const leaseOwner = event.holder ?? null;
    return agentInScope({
      spaceWide: !scope.mine,
      mineAddress: scope.address,
      leaseOwner,
      recordSpawnedBy: event.spawnedBy,
    });
  };
}

/** Whether one event survives the caller's `--only` and `--hide`. */
export function passesStates(options: Pick<EventsOptions, "only" | "hide">): (event: NotifyEvent) => boolean {
  return (event) => (options.only === null || options.only.has(event.newState)) && options.hide?.has(event.newState) !== true;
}

/** Both predicates must pass. */
function both(first: (event: NotifyEvent) => boolean, second: (event: NotifyEvent) => boolean): (event: NotifyEvent) => boolean {
  return (event) => first(event) && second(event);
}

export async function cmdEvents(services: Services, args: string[]) {
  const options = parseEventsOptions(args, "events");
  await streamEvents(services, "events", options, passesStates(options));
}

export async function cmdMonitor(services: Services, args: string[]) {
  const options = parseEventsOptions(args, "monitor");
  const shows = both(onMonitor(services.settings.current().monitor.on), passesStates(options));
  await streamEvents(services, "monitor", options, shows);
}

async function streamEvents(services: Services, verb: StreamVerb, options: EventsOptions, shows: (event: NotifyEvent) => boolean) {
  await ensureDaemon(services.orchDir, services.logger, services.machine.getenv, services.machine.environ);
  const self = await whoAmI(services);
  if (options.scope === "any") refuseNonOperatorOverride(self, "--all");
  const fleet = await readFleet(services, true);
  const items = await eventsItems(services, options, fleet, self);
  const scope = resolveCallerScopeOf(options.scope, self);
  const accepts = eventAcceptor(options, items, scope, self.space);
  const context: EventsContext = { options, accepts, emit: eventWriter(options, shows, services.settings.current().monitor.summary_chars) };
  // Notification delivery is orchd's, not the client's: the daemon fans every
  // transition out to the sinks configured in settings.json whether or not
  // anyone is streaming. `orch events` only renders.
  const transport = startEventsLiveStream(options, scope, {
    verb,
    writeNotice: (line) => process.stdout.write(line),
    startTransport: () => startEventsTransport(context, services, verb),
    ownedAgents: () => ownedAgentCount(scope, fleet.views),
  });
  process.on("SIGINT", () => { void transport.close(); });
  process.on("SIGTERM", () => { void transport.close(); });
  await transport.done;
}

export async function cmdNotify(services: Services, args: string[]) {
  const invocation = parseCommand("notify", args);
  const { command, flags, positional } = invocation;
  if (command.name !== "test" || positional.length) throw usageError(invocation);
  const json = flags.has("--json");
  const state = flags.value("--state") ?? "blocked";
  if (!isAgentState(state) || state === "asking") throw usageError(invocation, `--state cannot be "${state}"`);
  if (!services.settings.current().notify.length) {
    services.logger.error("notify.no-sinks", { sinkCount: 0 });
    process.stdout.write("notify test: no sinks configured\n");
    process.exitCode = EXIT_CODES.failure.code;
    return;
  }
  // The sinks run where notifications are delivered: in orchd.
  const { results } = await readRpc(services, "notify-test", { state });
  if (json) process.stdout.write(JSON.stringify(results) + "\n");
  else for (const { sink, ok } of results) process.stdout.write(`notify ${sink}: ${ok ? "ok" : "fail"}\n`);
  if (results.some((result) => !result.ok)) process.exitCode = EXIT_CODES.failure.code;
}

export interface EventsLiveStreamPorts {
  /** The verb that armed the stream, named in the notice so a person knows which one is silent. */
  verb?: StreamVerb;
  writeNotice: (line: string) => void;
  startTransport: () => EventsTransport;
  /** Whether stdout is a terminal, so the banner reaches a person rather than a parser. */
  toTerminal?: boolean;
  /** How many agents the caller owns. Injected like every other fact this
   *  function needs, so the store stays out of the stream's setup. */
  ownedAgents?: () => number;
}

export function startEventsLiveStream(options: EventsOptions, scope: ResolvedCallerScope, ports: EventsLiveStreamPorts): EventsTransport {
  // Ahead of the banner, and never suppressed: a parser and a person are equally
  // misled by a stream that cannot fire, and the harness reading it is the one
  // that will sit on it for an hour.
  const owned = ports.ownedAgents?.() ?? 0;
  if (!options.json && scope.mine && owned === 0) ports.writeNotice(emptyScopeNotice(ports.verb ?? "events"));
  const notice = eventsScopeNotice(options, scope, ports.toTerminal);
  if (notice !== null) ports.writeNotice(`${notice}\n`);
  return ports.startTransport();
}

/** The agents this caller owns right now. Zero leaves only the caller's own mail on its stream. */
function ownedAgentCount(scope: ResolvedCallerScope, views: readonly AgentView[]): number {
  if (!scope.mine || scope.address === undefined) return 0;
  let owned = 0;
  for (const record of views) {
    const leaseOwner = record.heldBy?.orchId ?? null;
    if (agentInMineScope({ mineAddress: scope.address, leaseOwner, recordSpawnedBy: record.spawnedBy ?? undefined })) owned += 1;
  }
  return owned;
}

/** What a caller owning nothing is told: its own mail is all the stream carries until it spawns. */
function emptyScopeNotice(verb: StreamVerb): string {
  return `orch ${verb}: you own no agents yet, so only mail sent to you arrives on this stream now.`
    + " It covers whatever you spawn or dispatch to from here on; --all watches the rest of your space now.\n";
}

export function eventsScopeNotice(
  options: EventsOptions,
  scope: ResolvedCallerScope,
  toTerminal: boolean = process.stdout.isTTY === true,
): string | null {
  if (options.sinceSeq !== undefined || options.targets.length > 0) return null;
  // The notice is for a PERSON watching. json means a parser is reading stdout, and a
  // redirected stream means a harness is: there the banner is one more line to wake up
  // for, on a stream whose every other line is a real transition.
  if (options.json || !toTerminal) return null;
  return scope.mine
    ? "watching my agents from now on"
    : "watching all agents from now on";
}

/** `--since-seq <seq>`, or a refusal: a replay point that is not an integer names no event. */
function readSinceSeq(invocation: Invocation, value: string | undefined): number | undefined {
  if (value === undefined) return undefined;
  const parsed = Number(value);
  if (!Number.isSafeInteger(parsed)) throw usageError(invocation, `--since-seq needs an integer, got "${value}"`);
  return parsed;
}

/** A state list as a set, or null when the flag is absent. */
function readStates(invocation: Invocation, flag: string): ReadonlySet<string> | null {
  const names = readNameList(invocation, flag, invocation.flags.value(flag));
  return names === null ? null : new Set(names);
}

/** A named target, refused when blank so it cannot widen the stream. */
function namedTarget(invocation: Invocation, value: string): string {
  const trimmed = value.trim();
  if (!trimmed) throw usageError(invocation, "--agent needs a target");
  return trimmed;
}

export function parseEventsOptions(args: string[], verb: StreamVerb = "events"): EventsOptions {
  // Bare `orch events` is every state of every agent you own, in readable lines,
  // self-contained enough to act on without a second command. Flags narrow the states
  // (`--only`, `--hide`) or widen it to the rest of your space (`--all`).
  // `orch monitor` takes the same flags over the `monitor.on` states.
  const invocation = parseCommand(verb, args);
  const { flags, positional } = invocation;
  if (positional.length) throw usageError(invocation);
  return {
    json: flags.has("--json"),
    sinceSeq: readSinceSeq(invocation, flags.value("--since-seq")),
    once: flags.has("--once"),
    scope: flags.has("--all") ? "any" : "auto",
    only: readStates(invocation, "--only"),
    hide: readStates(invocation, "--hide"),
    targets: flags.values("--agent").map((value) => namedTarget(invocation, value)),
  };
}

/** The presence keys a `--agent` narrowed stream accepts; every live scoped key when unnarrowed. */
async function eventsItems(services: Services, options: EventsOptions, fleet: Awaited<ReturnType<typeof readFleet>>, self: Awaited<ReturnType<typeof whoAmI>>): Promise<Set<string>> {
  const items = new Set<string>();
  if (!options.targets.length) {
    const views = new Map(fleet.views.map((view) => [view.id, view]));
    const presences = scopeToSpace(
      spaceOfIn(views),
      fleet.presence.filter((presence) => presence.liveness !== "dead" && looksLikePaneKey(presence.key)),
      (presence) => presence.key,
      self.space,
      { all: false },
    );
    for (const presence of presences) items.add(presence.key);
  }
  for (const target of options.targets) {
    const { entity } = await resolveEntity(services, target, { all: false });
    if (!entity.presence) die(`Target "${target}" has no agent dir to watch.`);
    items.add(entity.presence.key);
  }
  // An empty fleet is a valid watch: workers may be spawned after this command starts.
  return items;
}

/** `summaryChars` is `monitor.summary_chars`: how much of a report a text line keeps. */
export function renderEvent(event: NotifyEvent, json: boolean, streamSeq: number, summaryChars: number, space = event.space ?? null): string {
  const coordinate = space !== null && space !== undefined && space.length > 0 ? space : null;
  return json ? renderEventJson(event, coordinate, streamSeq) : renderEventLine(event, coordinate, summaryChars);
}

function renderEventJson(event: NotifyEvent, coordinate: string | null, streamSeq: number): string {
  const { space: _space, ...withoutSpace } = event;
  const payload = coordinate === null
    ? { ...withoutSpace, streamSeq }
    : { ...withoutSpace, space: coordinate, streamSeq };
  const printed: NotifyEvent = payload;
  return JSON.stringify(printed);
}

function eventWriter(options: EventsOptions, shows: (event: NotifyEvent) => boolean, summaryChars: number): (event: NotifyEvent, streamSeq: number) => boolean {
  return (event, streamSeq): boolean => {
    if (!shows(event)) return false;
    process.stdout.write(`${renderEvent(event, options.json, streamSeq, summaryChars)}\n`);
    return true;
  };
}

/** The durable question row rendered as the same asking event shape as a live transition. */
function pendingQuestionEvent(question: PendingQuestionView): NotifyEvent {
  return {
    key: question.agentId,
    host: question.host,
    agent: question.name,
    name: question.name,
    tab: null,
    model: null,
    type: "asking",
    oldState: "asking",
    newState: "asking",
    task: `Q: ${question.question}`,
    ts: new Date(question.askedAt).toISOString(),
    askCount: 1,
    gaveUp: false,
  };
}

/**
 * The daemon is the only event source, and this subscription outlives it: a
 * daemon restart drops the socket, the subscriber redials with backoff and
 * replays what the new instance still holds. One subscription covers the whole
 * session, so an orchestrator never has to poll `orch status` to notice a
 * worker went blocked.
 */
export function startEventsTransport(context: EventsContext, services: DaemonClient, verb: StreamVerb): EventsTransport {
  let resolveDone: (() => void) | undefined;
  const done = new Promise<void>((resolve) => {
    resolveDone = resolve;
  });
  let closed = false;
  let subscription: ReturnType<typeof subscribeEvents> | undefined;
  const requests: Promise<unknown>[] = [];
  let closing: Promise<void> | undefined;
  const transport: EventsTransport = {
    done,
    close: () => {
      if (closing !== undefined) return closing;
      closed = true;
      subscription?.close();
      closing = Promise.allSettled(requests).then(() => { resolveDone?.(); });
      return closing;
    },
  };
  const daemonSettings = services.settings.effective().daemon;
  const timeoutMs = daemonSettings.request_timeout_ms;
  const pending = rpcCall(services.orchDir, "questions", { caller: callerCredential(services.machine.getenv) }, timeoutMs, services.machine.getenv);
  const openSubscription = (place?: EventLogPlace): void => {
    if (closed) return;
    subscription = subscribeEvents(
      services.orchDir,
      {
        ...(place === undefined ? {} : { place }),
        logger: services.logger,
        stream: process.pid,
        verb,
        caller: callerCredential(services.machine.getenv),
        timeoutMs,
        reconnectBaseMs: daemonSettings.reconnect_base_ms,
        reconnectCapMs: daemonSettings.reconnect_cap_ms,
      },
      (value, streamSeq) => {
        if (closed) return;
        const parsed = NOTIFY_EVENT.safeParse(value);
        if (!parsed.success || !context.accepts(parsed.data)) return;
        if (context.emit(parsed.data, streamSeq) && context.options.once) void transport.close();
      },
      services.machine.getenv, (refusal) => {
        process.stdout.write(`${refusal}\n`);
        void transport.close();
      },
    );
  };
  const sinceSeq = context.options.sinceSeq;
  if (sinceSeq === undefined) openSubscription();
  else requests.push(rpcCall(services.orchDir, "subscribe-events", {}, timeoutMs, services.machine.getenv)
    .then(({ place }) => { if (!closed) openSubscription({ ...place, seq: sinceSeq }); })
    .catch(() => { if (!closed) openSubscription(); }));
  requests.push(pending.then((value) => {
    if (closed) return;
    for (const question of value.questions) {
      if (closed) break;
      const event = pendingQuestionEvent(question);
      if (!context.accepts(event)) continue;
      if (context.emit(event, 0) && context.options.once) {
        void transport.close();
        break;
      }
    }
  }).catch(() => {
    // The live subscription remains authoritative if the snapshot RPC is unavailable.
  }));
  return transport;
}
