// The one handler table orchd serves: every RPC method, bound to one daemon state.
// It lives apart from the boot so a test can serve the real daemon in-process.
import { MS_PER_SECOND } from "../../../units.ts";
import { globalSettings, lockRulingSettings } from "../project-settings.ts";
import { boot } from "../boot.ts";
import type { DaemonState } from "../state.ts";
import { agentView } from "../../../store/agent-view.ts";
import { FORM_SESSION_OWNER } from "../../../types/form.ts";
import type { OrchDir } from "../../../types/core.ts";
import { dispatch, message } from "./write.ts";
import { newestEventSeq } from "../../../store/event-rows.ts";
import { eventLogId } from "../replay.ts";
import { awaitAnswer, clearSession, dropAgentQuestion, enqueue, listPendingQuestions, reclaim, recordAgentQuestion, moveHandle, setModel, spawnHeadless } from "./lifecycle.ts";
import { adopt, detach, orphans, reap, reapCandidateList, rename } from "./lease.ts";
import { createSpace, deleteSpace, focusSpace, renameSpace, spaceListings } from "./space.ts";
import { approveSignedAnywhere, challengeGrantAnywhere, decideGrantAnywhere, listGrantsEverywhere, peerGrant, peerGrants } from "./grant-linked.ts";
import { readSigner, setSigner, testSigner } from "./grant-signer.ts";
import { agentReaderOf, checkHost, forgetHost, readAgentAnywhere } from "./host.ts";
import { abortAnywhere, closeAnywhere, peerDrive } from "./drive.ts";
import { paneAnywhere } from "./pane.ts";
import { adoptAgent } from "./adopt.ts";
import { applyLifecycle } from "./relaunch.ts";
import { waitAnywhere } from "./wait.ts";
import { lockCommand, unlockCommand } from "./command-lock.ts";
import { gateToolCall } from "./tool-gate.ts";
import { changePromptEntriesOn, installSkillsOn, readSettings, writeSettings } from "./settings.ts";
import { cancelQueued, editQueued, intakeQueued, listQueued, reapQueued, takeOnQueued } from "./queue.ts";
import { cleanStore } from "./clean.ts";
import { endStreams } from "./streams.ts";
import { authorizeHostHandler, hostKey, scanHost, trustHost } from "./host-add.ts";
import { agentWorktree, peerWorktreeHandler, reviewsOf } from "./review.ts";
import { agentStatusOf, capacityOf, fleetSnapshot, processLive, runOf, runsOf } from "./fleet.ts";
import { resolveLifecycleEntity, resolveTargetEntity } from "./resolve.ts";
import { closeTargets } from "./close.ts";
import { callerSelf } from "./self.ts";
import { peerStatus, statusAnywhere } from "./status.ts";
import { ownedAgents } from "./owned.ts";
import { harnessCatalogues, refreshCatalogues, syncHarnessFiles } from "./harness.ts";
import { admitModelFor } from "../spawn/models.ts";
import { spawnAgents, tileAgent } from "../spawn/index.ts";
import { closeCouncilNamed, conveneCouncil, councilRound, councilMessage, councilScores } from "../council.ts";
import { tabVerb } from "../tabs.ts";
import { publishFromOrchd } from "../events.ts";
import { acceptPromptReport, acceptResultReport, acceptStatusReport } from "../status-report.ts";
import { harnessEventFromReport, heldAgentHost } from "../status-events.ts";
import { restartOrchd } from "../held-ending.ts";
import { packageManifest } from "../../../util.ts";
import { checkRelease, commandInstaller, updateOrch } from "../update.ts";
import { recordControlOutcome } from "../control-outcomes.ts";
import { ackOutboxRow } from "../outbox.ts";
import type { ControlOutcomeReport } from "../../../types/agent.ts";
import type { RpcHandlers, RpcRequestContext } from "../../../types/daemon.ts";
import { RPC_RESULTS, type ParamsOf } from "../../../protocol/methods.ts";
import type { NotifyEvent } from "../../../protocol/notify.ts";
import { selectOpenOutboxForTarget } from "../../../store/outbox-rows.ts";
import { activePaneHud } from "../../../backends/hud.ts";
import { peerView } from "../peer-view.ts";
import { pairOrchs, peerOrchs, unpairOrchs } from "../peer-orchs.ts";
import { readMail } from "../mail.ts";
import { governed, governedOrPeer } from "../governance.ts";
import type { PaneLabels } from "../../../protocol/shapes/fleet.ts";
import { peerHandlers } from "./peer.ts";
import { screenHandlers } from "./screen.ts";
import { machineHandlers } from "./machine.ts";
import { hostedPid } from "../../../local-process.ts";

/** One handler that wakes the work loop once it has run. */
function waking<P, R>(state: DaemonState, handler: (params: P) => R): (params: P) => R {
  return (params) => {
    const result = handler(params);
    state.wake.wake();
    return result;
  };
}

/** Whether a harness report about `key` is ignored: orchd owns the state of an agent whose form it reports itself. */
function harnessReportIgnored(directory: OrchDir, key: string): boolean {
  const form = agentView(directory, key)?.form ?? null;
  return form !== null && FORM_SESSION_OWNER[form] === "orchd";
}

/** The id a peer's request is remembered under: one host's ids never meet another's. */
function receiptId(context: RpcRequestContext): string | null {
  return context.peer === undefined || context.once === undefined ? null : `${context.peer}:${context.once}`;
}

export function rpcHandlers(state: DaemonState): RpcHandlers {
  const directory = state.directory;
  const services = state.services;
  const publish = (event: NotifyEvent): void => { publishFromOrchd(state, event); };
  return {
    "daemon-status": () => ({
      pid: process.pid,
      startedAt: state.startedAt.toISOString(),
      uptimeSec: Math.floor((services.machine.now() - state.startedAt.getTime()) / MS_PER_SECOND),
      codeHash: boot.codeHash,
      socket: state.server?.transport ?? "unknown",
      tcpEndpoint: state.server?.tcpEndpoint,
      subsystems: {
        workLoop: state.workLoopRunning ? "running" : "stopped",
        livenessTick: state.livenessTick ? "running" : "stopped",
        settingsWatch: state.services.settingsHandler.following() ? "running" : "stopped",
      },
      held: state.held.count(),
    }),
    "subscribe-events": () => ({ subscribed: true, place: { seq: newestEventSeq(directory), log: eventLogId(directory, services.machine.now()) } }),
    // A bundled harness links no plexer, so the two things it used to ask its
    // pane directly it now asks orchd, the only process that talks to one.
    "environment-labels": async (params) => {
      const id = params.id;
      let reported: PaneLabels | null = null;
      await activePaneHud(state.services.here, id, directory).readLabels((labels) => { reported = labels; });
      return reported;
    },
    "peer-view": (params) => {
      const keys = params.keys ?? [];
      return peerView(state.services.here, directory, params.ownKey, keys, params.allSpaces === true, params.projectRoot);
    },
    notify: (event: ParamsOf<"notify">) => {
      const { newState } = event;
      const display = services.settings.current().notification;
      if (newState === "asking") {
        const composed: NotifyEvent = { ...event, host: heldAgentHost(directory, event.key), type: "asking", newState: "asking", askCount: 1, gaveUp: false };
        activePaneHud(state.services.here, event.key, directory).notify(composed, display);
        return { ok: true };
      }
      const composed: NotifyEvent = { ...event, host: heldAgentHost(directory, event.key), type: "transition", newState };
      activePaneHud(state.services.here, event.key, directory).notify(composed, display);
      return { ok: true };
    },
    "report-status": waking(state, (params) => harnessReportIgnored(directory, params.key) ? { ok: true } : acceptStatusReport(state.services.here, directory, params.key, params.status, publish, state.services.machine.now())),
    "report-result": waking(state, (params) => harnessReportIgnored(directory, params.key) ? { ok: true } : acceptResultReport(directory, params.key, params.result, state.services.machine.now())),
    "report-prompt": waking(state, (params) => acceptPromptReport(state.services.here, directory, params.key, params.prompt, params.delivery, publish, state.services.machine.now())),
    "report-harness-event": (params) => {
      if (harnessReportIgnored(directory, params.key)) return { ok: true };
      const summaryChars = services.settings.current().daemon.harness_event_chars;
      for (const reported of params.events) publish(harnessEventFromReport(directory, params.key, reported, summaryChars));
      return { ok: true };
    },
    "tool-gate": (params) => gateToolCall(directory, lockRulingSettings(state, params.key, params.cwd), params, services.machine.getenv, services.machine.environ),
    "command-lock": ({ pid, ...params }) => lockCommand(state.services.here, directory, lockRulingSettings(state, params.agent, params.cwd), { ...params, process: hostedPid(state.services.here, pid), now: services.machine.now }, publish),
    "command-unlock": (params) => unlockCommand(directory, hostedPid(state.services.here, params.pid)),
    status: (params) => statusAnywhere(state, params),
    "peer-status": (_params, _emit, context) => peerStatus(state, context),
    attach: (params) => {
      const key = params.key;
      return { attached: true, open: selectOpenOutboxForTarget(directory, key).length };
    },
    dispatch: governed(state, (params) => dispatch(state, params)),
    enqueue: (params) => enqueue(state, params),
    message: governed(state, waking(state, (params) => message(state, params))),
    "spawn-headless": governedOrPeer(state, (params, _emit, context) => spawnHeadless(state, params, context.peer)),
    spawn: governed(state, (params) => spawnAgents(state, params)),
    tile: governed(state, (params) => tileAgent(state, params)),
    "council-convene": governed(state, (params) => conveneCouncil(state, params)),
    "council-round": governed(state, (params) => councilRound(state, params)),
    "council-message": governed(state, (params) => councilMessage(state, params)),
    "council-close": governed(state, (params) => closeCouncilNamed(state, params)),
    "council-scores": (params) => councilScores(state, params),
    tab: governed(state, (params) => tabVerb(state, params)),
    "set-model": governed(state, (params) => setModel(state, params)),
    lifecycle: governed(state, (params) => applyLifecycle(state, params)),
    "clear-session": governed(state, (params) => clearSession(state, params)),
    abort: governed(state, (params) => abortAnywhere(state, params)),
    "agent-closed": governed(state, async (params) => {
      const closed = await closeAnywhere(state, params);
      state.wake.wake();
      return closed;
    }),
    "adopt-agent": governed(state, (params) => adoptAgent(state, params)),
    detach: governed(state, (params) => detach(state, params)),
    adopt: governed(state, (params) => adopt(state, params)),
    rename: governed(state, (params) => rename(state, params)),
    reap: governed(state, (params) => reap(state, params)),
    "reap-candidates": governed(state, (params) => reapCandidateList(state, params)),
    reclaim: governed(state, (params) => reclaim(directory, params, services.machine.now)),
    "set-handle": governed(state, (params) => moveHandle(state.services.here, directory, params, services.machine.now)),
    spaces: () => spaceListings(state),
    "space-focus": (params) => focusSpace(state, params),
    "space-create": governed(state, (params) => createSpace(state, params)),
    "space-rename": governed(state, (params) => renameSpace(state, params)),
    "space-delete": governed(state, (params) => deleteSpace(state, params)),
    grants: () => listGrantsEverywhere(state, globalSettings(state).grants),
    "grant-signer": () => readSigner(directory, globalSettings(state).grants, services.machine.getenv, services.machine.environ),
    hosts: () => ({ hosts: state.hosts.views() }),
    "host-check": (params) => checkHost(state, params),
    "host-forget": (params) => forgetHost(state, params),
    "host-scan": (params) => scanHost(state, params),
    "host-trust": (params) => trustHost(state, params),
    "host-key": (params) => hostKey(state, params),
    "host-authorize": authorizeHostHandler(state),
    "agent-read": (params) => readAgentAnywhere(state, params),
    "agent-pane": governed(state, (params) => paneAnywhere(state, params)),
    "agent-wait": (params) => waitAnywhere(state, params),
    "end-streams": () => endStreams(state),
    reviews: () => reviewsOf(state),
    "agent-worktree": governed(state, (params) => agentWorktree(state, params)),
    "peer-worktree": async (params, emit, context) => {
      const act = peerWorktreeHandler(state);
      const id = receiptId(context);
      if (id === null) return await act(params, emit, context);
      return RPC_RESULTS["peer-worktree"].parse(await state.receipts.once(id, async () => await act(params, emit, context)));
    },
    "settings-read": governedOrPeer(state, (params, _emit, context) => readSettings(state, params, context)),
    "settings-write": governedOrPeer(state, (params, _emit, context) => writeSettings(state, params, context)),
    "skills-install": governedOrPeer(state, (params, _emit, context) => installSkillsOn(state, params, context)),
    "prompt-entries": governedOrPeer(state, (params, _emit, context) => changePromptEntriesOn(state, params, context)),
    "settings-reload": () => {
      state.services.settingsHandler.reload();
      return { ok: true };
    },
    "harness-catalogues": (params, _emit, context) => harnessCatalogues(state, params, context),
    "catalogue-refresh": (params, _emit, context) => refreshCatalogues(state, params, context),
    "admit-model": (params) => admitModelFor(state, params),
    "harness-files-sync": () => syncHarnessFiles(state),
    ...machineHandlers(state),
    ...screenHandlers(state, () => state.held),
    ...peerHandlers(state.services.here, agentReaderOf(state)),
    "peer-grants": (_params, _emit, context) => peerGrants(directory, context),
    "peer-grant": (params, _emit, context) => peerGrant(directory, params, context, services.machine.now),
    "peer-drive": async (params, _emit, context) => {
      const id = receiptId(context);
      if (id === null) return await peerDrive(state, params, context);
      return RPC_RESULTS["peer-drive"].parse(await state.receipts.once(id, () => peerDrive(state, params, context)));
    },
    grant: governed(state, (params) => decideGrantAnywhere(state, globalSettings(state).grants, params)),
    "grant-challenge": governed(state, (params) => challengeGrantAnywhere(state, globalSettings(state).grants, params)),
    "grant-signed": governed(state, (params) => approveSignedAnywhere(state, globalSettings(state).grants, params)),
    "grant-test": governed(state, (params) => testSigner(directory, globalSettings(state).grants, params, services.machine.getenv, services.machine.environ)),
    "grant-signer-set": governed(state, (params) => setSigner(directory, globalSettings(state).grants, params, services.machine.getenv, services.machine.environ)),
    "queue-list": (params) => listQueued(directory, params),
    "queue-cancel": governed(state, (params) => cancelQueued(directory, params, state.services.machine.now())),
    "queue-edit": governed(state, (params) => editQueued(directory, params)),
    "queue-take-on": governed(state, (params) => takeOnQueued(directory, params)),
    "queue-reap": governed(state, (params) => reapQueued(directory, params)),
    "queue-intake": governed(state, (params) => intakeQueued(directory, params, state.services.machine.now())),
    clean: governed(state, (params) => cleanStore(state.services.here, directory, globalSettings(state).worktrees, services.logger, params, services.machine.now, services.machine.getenv)),
    fleet: (params) => fleetSnapshot(state, params),
    capacity: (params) => capacityOf(state, params),
    runs: (params) => runsOf(state, params),
    run: (params) => runOf(directory, params),
    "agent-status": (params) => agentStatusOf(directory, params),
    "process-live": (params) => processLive(state.services.here, directory, params),
    "resolve-target": (params) => resolveTargetEntity(state, params),
    self: (params) => callerSelf(state.services.here, directory, params),
    "resolve-lifecycle": (params) => resolveLifecycleEntity(state, params),
    "close-targets": (params) => closeTargets(state, params),
    "owned-agents": (params) => ownedAgents(state, params),
    orphans: () => orphans(state),
    orchs: (params) => ({ orchs: peerOrchs(state.services.here, directory, params.caller) }),
    "orch-pair": (params) => pairOrchs(state.services.here, directory, services.machine.now(), params),
    "orch-unpair": (params) => unpairOrchs(state.services.here, directory, params),
    "mail-text": (params) => readMail(state.services.here, directory, params.caller, params.code),
    question: (params) => recordAgentQuestion(directory, params),
    "await-answer": (params) => awaitAnswer(directory, params),
    "drop-question": (params) => dropAgentQuestion(directory, params, services.machine.now),
    questions: (params) => listPendingQuestions(state, params),
    ack: (params) => ackOutboxRow(state, params.id),
    "control-outcome": (params) => {
      const report: ControlOutcomeReport = {
        id: params.id,
        key: params.key,
        command: params.command,
        requested: params.requested,
        ...(params.applied === undefined ? {} : { applied: params.applied }),
        ...(params.error === undefined ? {} : { error: params.error }),
      };
      recordControlOutcome(directory, services.machine.now(), report);
      return { ok: true };
    },
    reload: (_params, _emit, context) => {
      context.afterReply(() => restartOrchd(state));
      return { ok: true };
    },
    "update-check": () => checkRelease(globalSettings(state).update, packageManifest(), fetch),
    update: governed(state, (params, _emit, context) => {
      const settings = globalSettings(state).update;
      return updateOrch({ settings, installed: packageManifest(), fetcher: fetch, install: commandInstaller(settings), restart: () => { context.afterReply(() => restartOrchd(state)); } }, params);
    }),
  };
}
