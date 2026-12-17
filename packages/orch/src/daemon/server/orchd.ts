
import "../../store/suppress-sqlite-warning.ts";
import { HostLinks } from "../../hosts/link.ts";
import { closeOrphanedHostLinks } from "../../store/host-rows.ts";
import { socketAnswers } from "./state.ts";
import { boot } from "./boot.ts";
import { PtyHold } from "./held.ts";
import { endHeldAgents } from "./held-ending.ts";
import { endSessionAgent, endSessionAgents } from "./session-agents.ts";
import { bindHeadlessExit, bindHeldPtys } from "../../backends/registry.ts";
import { nodePtyProvider } from "../../pty/node-pty.ts";
import { nodePipes } from "../../pty/node-pipes.ts";
import type { DaemonState } from "./state.ts";
import { deliverTaskPrompt, outboxDeps } from "./handlers/write.ts";
import { rpcHandlers } from "./handlers/table.ts";
import { daemonStartRefusal } from "../client/process.ts";
import { acquireDaemonLock, acquireDaemonRegistration, releaseDaemonLock, releaseDaemonRegistration } from "./ownership.ts";
import { startRpcServer } from "./rpc.ts";
import { Receipts } from "./receipts.ts";
import { logLevelFor } from "../../settings/read.ts";
import { createServices, daemonServicesOf } from "../../services.ts";
import { rememberHere } from "../../hosts/identity.ts";
import { machineFromProcess } from "../../machine.ts";
import { createModelCatalogue } from "../../adapters/model-catalogue.ts";
import { runWorkLoop } from "./work-loop.ts";
import { publishFromOrchd } from "./events.ts";
import { applyHostEvent, reconcileHostAgents } from "./host-events.ts";
import { startLivenessTick } from "./status-report.ts";
import { forgetCapacity } from "./capacity.ts";
import { probeAllProcesses } from "../../presence/store.ts";
import { errorMessage, errorTrace } from "../../util.ts";
import { realpathSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { drainOutbox, redeliverOpenRows } from "./outbox.ts";
import { outboxWaitSince, outboxWakeCount, wakeOutbox } from "./waiters.ts";
import { selectNextOutboxAttempt } from "../../store/outbox-rows.ts";
import { isAgentId } from "../../shared/agent-id.ts";
import { LAUNCH_ENV, launchCredential, readLaunchCredential } from "../../identity/launch.ts";
import { refreshAdapterCatalogues, warmAdapterCatalogues } from "../../adapters/registry.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { PaneStatusSnapshot } from "../../types/plexer.ts";
import type { OrchSettings } from "../../types/settings.ts";
import { createPanePainter } from "./pane-painter.ts";
import { createWakeSignal } from "./wake.ts";
import { closeAllStores, livePresenceHolders, reportDrains, reportWriteFailures, StoreSkewError, storeSkewAdvice } from "../../store/connection.ts";
import { flushPresenceHistory, reportHistoryFailures } from "../../presence/history.ts";
import { onRunUpserted } from "../../store/run-rows.ts";
import { scoreFinishedRun } from "./council.ts";
import { observeToolExec } from "../../backends/tool-exec.ts";

/**
 * Drains the outbox, then waits until it is woken or until the next retry comes due, until orchd
 * stops. The wait reads the wake count taken before the drain, so a wake that lands during the
 * drain ends the wait at once.
 */
async function runOutboxLoop(state: DaemonState): Promise<void> {
  const { directory, services } = state;
  const signal = state.outboxController.signal;
  while (!signal.aborted) {
    const seen = outboxWakeCount();
    // A failed pass waits for a wake alone: the retry time it could not read is not known.
    let waitMs: number | undefined;
    try {
      await drainOutbox(directory, outboxDeps(state));
      const now = state.services.machine.now();
      const retryAt = selectNextOutboxAttempt(directory, now);
      waitMs = retryAt === undefined ? undefined : retryAt - now;
    } catch (error: unknown) {
      services.logger.error("outbox.drain-failed", { error: errorMessage(error) });
    }
    if (signal.aborted) return;
    await outboxWaitSince(seen, waitMs);
  }
}

function logFatalAndExit(state: DaemonState, kind: string, error: unknown): void {
  state.fatalLogged = true;
  const message = error instanceof StoreSkewError
    ? storeSkewAdvice(state.directory, error, { spawned: launchCredential(state.services.machine.getenv) !== null, liveWorkers: livePresenceHolders(state.services.here, state.directory).workers.length > 0 })
    : errorMessage(error);
  state.services.logger.error("daemon.crashed", { kind, message, trace: errorTrace(error) });
  process.exit(1);
}

async function shutDown(state: DaemonState, reason: string): Promise<void> {
  const directory = state.directory;
  state.services.logger.info("daemon.stopping", { reason });
  state.outboxController.abort();
  wakeOutbox();
  state.livenessTick?.stop();
  state.services.settingsHandler.stop();
  state.hosts.closeAll();
  // Stopping ends every agent whose PTY this orchd holds; `orch daemon stop` asked first.
  endHeldAgents(state, `stopped (${reason})`);
  await endSessionAgents();
  state.held.killAll();
  state.workController.abort();
  await state.workLoop;
  await state.server?.close();
  flushPresenceHistory();
  closeAllStores();
  releaseDaemonLock(directory);
  releaseDaemonRegistration(state.services.machine.getenv);
  state.services.logger.info("daemon.stopped", { pid: process.pid });
  process.exit(0);
}

/** The model settings a harness catalogue answers for, as one comparable value. */
/** What an agent's pane shows after one event, or null for an event that leaves the pane as it is. */
function paneShownFor(event: NotifyEvent): PaneStatusSnapshot | null {
  switch (event.type) {
    case "transition":
    case "asking":
      return { state: event.newState, cost: event.cost ?? 0, ...(event.task === undefined ? {} : { task: event.task }) };
    case "closed":
      return { state: "closed", cost: 0 };
    case "message":
    case "harness":
    case "task":
      return null;
    default: {
      const exhaustive: never = event;
      return exhaustive;
    }
  }
}

function modelChoicesOf(settings: OrchSettings | null): string {
  return JSON.stringify([settings?.defaults.models, settings?.models]);
}

/** Claim both the machine registration and this store's daemon lock, or report refusal. */
async function claimDaemonOwnership(state: DaemonState): Promise<boolean> {
  const directory = state.directory;
  const answers = await socketAnswers(directory, state.services.machine.getenv);
  const registration = acquireDaemonRegistration(directory, state.services.machine.getenv);
  if (!registration.acquired) {
    const live = registration.registration;
    // The refused daemon exits silently, so its log line is the only record of why.
    state.services.logger.warn("daemon.refused", { reason: live ? daemonStartRefusal(live) : "machine registration", pid: live?.pid ?? null, socket: live?.socket ?? null });
    return false;
  }
  if (acquireDaemonLock(directory, state.startedAt, state.boot, () => answers)) return true;
  releaseDaemonRegistration(state.services.machine.getenv);
  state.services.logger.warn("daemon.refused", { reason: "backing store lock" });
  return false;
}

/** Reject a malformed launch credential before trying to claim the daemon. */
function validateDaemonLaunch(state: DaemonState): void {
  const launch = readLaunchCredential(state.services.machine.getenv);
  if (launch.kind !== "malformed") return;
  state.services.logger.error("launch.invalid-key", { value: launch.value });
  throw new Error(`${LAUNCH_ENV} is set but is not an agent id: ${JSON.stringify(launch.value)}`);
}

export async function startDaemon(): Promise<DaemonState> {
  const client = createServices({ machine: machineFromProcess(), proc: "orchd" });
  const bootState = boot(client.machine.getenv);
  // Settings are the base layer: composed first, held as state, and every subsystem above is
  // served from them or told of their changes.
  const services = daemonServicesOf(client, createModelCatalogue(client.orchDir, client.logger, client.machine.now, client.machine.getenv), rememberHere(client.host, client.machine.hostname));
  const settingsHandler = services.settingsHandler;
  const directory = services.orchDir;
  // orchd holds a held or headless agent's process, so its exit is an event: liveness is read at once.
  const processEnded = (): void => { state.livenessTick?.pass(); };
  const held = new PtyHold(nodePtyProvider(), () => services.settings.current().pty, (key, exit, screen) => {
    const fields = { exitCode: exit.exitCode, signal: exit.signal, screen };
    if (exit.exitCode === 0) services.logger.info("held.exit", fields, { agentId: key });
    else services.logger.warn("held.exit", fields, { agentId: key });
  }, processEnded);
  // A reset, reload or answer typed into a held agent reaches its PTY through the held backend.
  bindHeldPtys(held);
  bindHeadlessExit(processEnded);
  const state: DaemonState = {
    services,
    boot: bootState,
    startedAt: new Date(services.machine.now()),
    directory,
    workController: new AbortController(),
    wake: createWakeSignal(),
    server: undefined,
    workLoop: undefined,
    workLoopRunning: false,
    outboxController: new AbortController(),
    livenessTick: undefined,
    receipts: new Receipts(() => services.settings.current().links.receipt_ttl_ms),
    hosts: new HostLinks({
      here: services.here,
      orchDir: directory,
      settings: () => services.settings.current(),
      logger: services.logger,
      changed: () => { if (probeAllProcesses(services.here, directory)) forgetCapacity(directory); },
      events: (host, event) => { applyHostEvent(state, host, event); },
      agents: (host, rows, askedAt) => { reconcileHostAgents(state, host, rows, askedAt); },
    }),
    held,
    pipes: nodePipes,
    fatalLogged: false,
  };
  if (invokedAsMain()) {
    process.on("uncaughtException", (error: unknown) => logFatalAndExit(state, "uncaught exception", error));
    process.on("unhandledRejection", (reason: unknown) => logFatalAndExit(state, "unhandled rejection", reason));
    process.on("exit", (code) => { if (code !== 0 && !state.fatalLogged) state.services.logger.error("daemon.exited", { code }); });
  }
  reportWriteFailures((error) => state.services.logger.error("store.write-failed", { error: errorMessage(error) }));
  reportHistoryFailures((error) => state.services.logger.error("history.append-failed", { error: errorMessage(error) }));
  onRunUpserted((directory, run) => { scoreFinishedRun(services.here, directory, run, state.services.machine.now()); });
  observeToolExec((exec) => {
    const fields = { binary: exec.binary, args: exec.args.join(" "), attempt: exec.attempt, ok: exec.ok, elapsedMs: exec.elapsedMs };
    const slowMs = state.services.settings.current().logging.slow_tool_ms;
    if (exec.elapsedMs >= slowMs) state.services.logger.warn("tool.slow", fields);
    else state.services.logger.debug("tool.exec", fields);
  });
  reportDrains((drain) => state.services.logger.trace("store.drained", { rows: drain.rows, batched: drain.batched, elapsedMs: drain.elapsedMs }));
  validateDaemonLaunch(state);
  if (!await claimDaemonOwnership(state)) return state;

  try {
    const settings = services.settings.current();
    services.logger.setLevel(logLevelFor(services.machine.getenv, services.settings.current()));
    const tcpPort = settings.daemon.tcp_port;
    state.server = await startRpcServer(services.here, directory, rpcHandlers(state), {
      codeHash: state.boot.codeHash,
      now: services.machine.now,
      holdsDaemonLock: true,
      logger: services.logger,
      subscriberQueueBytes: () => services.settings.current().daemon.subscriber_queue_bytes,
      monitor: () => services.settings.current().monitor,
      tcpPort,
      onTcpError: (error, port) => state.services.logger.error("daemon.tcp-listener-failed", { port, error: errorMessage(error) }),
      onBridgeAttached: (key) => {
        void redeliverOpenRows(directory, key, outboxDeps(state)).catch((error: unknown) => {
          state.services.logger.error("outbox.redeliver-failed", { target: key, error: errorMessage(error) });
        });
        state.wake.wake();
      },
    }, client.machine.getenv);
  } catch (error) {
    releaseDaemonLock(directory);
    releaseDaemonRegistration(client.machine.getenv);
    throw error;
  }

  // A link dies with the orchd that held it: the last instant each was seen is when it ended.
  closeOrphanedHostLinks(directory);
  // A caller on a linked host proves its process over that host's link.
  // Follow every host that runs an agent this one asked for, from the moment orchd starts.
  state.hosts.follow();

  // orchd gates every spawn on the catalogues; reading them at boot keeps that gate off the
  // harness binaries, and re-stamps whatever went stale while no daemon was running.
  warmAdapterCatalogues(state.services.models);

  // Each subsystem that holds something a setting shaped is told of the change and applies it
  // at once. The rest read the handler's held state when they act.
  settingsHandler.subscribe((change) => {
    state.services.logger.info("config.reloaded", change.kind === "project" ? { project: change.directory } : {});
  });
  settingsHandler.subscribe(() => { forgetCapacity(directory); });
  settingsHandler.subscribe((change) => {
    if (change.kind === "global") state.hosts.reconcile(services.settings.current());
  });
  settingsHandler.subscribe((change) => {
    if (change.kind === "global") services.logger.setLevel(logLevelFor(services.machine.getenv, services.settings.current()));
  });
  // A model settings change reaches the next spawn, never a running agent: re-asking the
  // harnesses is what lets a newly named model be offered and admitted.
  let modelChoices = modelChoicesOf(services.settings.currentOrNull() === null ? null : services.settingsFor(null).settings);
  settingsHandler.subscribe((change) => {
    if (change.kind !== "global") return;
    const nextChoices = modelChoicesOf(services.settingsFor(null).settings);
    if (nextChoices === modelChoices) return;
    modelChoices = nextChoices;
    refreshAdapterCatalogues(state.services.models).catch((error: unknown) => {
      state.services.logger.warn("models.refresh-failed", { error: errorMessage(error) });
    });
  });
  settingsHandler.followGlobal();
  const paintPane = createPanePainter(services.here, directory);
  const publishPresenceEvent = (event: NotifyEvent): void => {
    // The agent no longer paints its own pane: its bundle carries no plexer.
    const shown = paneShownFor(event);
    if (isAgentId(event.key) && shown !== null) paintPane(event.key, shown);
    // An agent whose process is gone lets go of the session orchd held for it, and of the server
    // that session borrowed.
    if (event.type === "transition" && event.newState === "exited") {
      void endSessionAgent(event.key).catch((error: unknown) => { state.services.logger.warn("held-session.end-failed", { message: errorMessage(error) }, { agentId: event.key }); });
    }
    publishFromOrchd(state, event);
    state.wake.wake();
  };
  state.livenessTick = startLivenessTick(services.here, directory, () => services.settings.current().daemon.liveness_poll_ms, publishPresenceEvent, services.logger, () => services.settings.current().retention.ended_agent_rows_ms, services.machine.now);
  state.workLoopRunning = true;
  state.workLoop = runWorkLoop(services.here, {
    orchDir: directory,
    wake: state.wake,
    tickMs: () => services.settings.current().daemon.work_tick_ms,
    now: services.machine.now,
    settings: services.settings,
    settingsFor: (directory) => services.settingsFor(directory),
    deliver: (key, text, id) => deliverTaskPrompt(state, key, text, id),
    signal: state.workController.signal,
    continuous: true,
    logger: services.logger,
    onEvent: (event) => { publishFromOrchd(state, event); },
  }, client.machine.getenv).finally(() => { state.workLoopRunning = false; });

  // The outbox drains when something changes: a write enters it, or an agent's status or link does.
  void runOutboxLoop(state);

  process.once("SIGTERM", () => void shutDown(state, "SIGTERM"));
  process.once("SIGINT", () => void shutDown(state, "SIGINT"));
  const tcp = state.server?.tcpEndpoint;
  state.services.logger.info("daemon.started", { pid: process.pid, hash: bootState.codeHash, transport: state.server?.transport ?? "unknown", tcp: tcp ?? null });
  return state;
}

function invokedAsMain(): boolean {
  const arg = process.argv[1];
  if (!arg) return false;
  try { return realpathSync(arg) === realpathSync(fileURLToPath(import.meta.url)); }
  catch { return false; }
}

if (invokedAsMain()) void startDaemon();
