// herdr pane HUD — the plexer-side half of an in-agent bridge.
//
// Everything in this file is gated on the herdr PLEXER (backend), not on any
// agent harness: pane custom-status metadata, pane/tab label lookup, and desktop
// notifications. CLAUDE.md Rule 10 forbids backend-gated code from living under
// `extensions/<harness>/`, so orchd depends on the plexer-neutral port
// (`src/backends/hud.ts`) and never imports this module; the port wires these
// functions in as its herdr provider — no herdr socket, event name, or shell-out
// ever appears outside `src/backends/herdr/`.
import { execFile } from "node:child_process";
import { PLEXER_TIMEOUTS } from "../../config.ts";
import { hudPaneRoles, resolveHudPane, type PaneHudProvider } from "../shared-hud.ts";
import { requestJsonLine } from "../../daemon/client/socket.ts";
import type { HerdrCli } from "./cli.ts";
import { herdrBackend } from "./index.ts";
import { herdrEnvironmentPresent } from "./detect.ts";
import { notificationText } from "../../notify/format.ts";
import { truncate } from "../../text.ts";
import type { BridgeNotifyEvent, PaneStatusSnapshot } from "../../types/plexer.ts";
import type { PaneLabels } from "../../protocol/shapes/fleet.ts";
import type { OrchDir } from "../../types/core.ts";
import type { NotificationSettings } from "../../types/settings.ts";

/** Base-36 radix for random HUD identifiers. */
const BASE36_RADIX = 36;
import { herdrReply, paneListReplySchema, tabListReplySchema, type HerdrPane, type HerdrTab } from "./wire.ts";
import type { Here } from "../../protocol/shapes/host.ts";

const HERDR_METADATA_SOURCE = "orch:bridge";
const CUSTOM_STATUS_MAX = 32;

/** Herdr's own report of where its server listens. Asked once and remembered:
 *  one server serves the machine, and orchd outside every session still has to
 *  reach it. Asking herdr beats guessing a path or storing one that goes stale. */
interface HudState {
  reportedSocket: Promise<string | null> | undefined;
  metadataSeq: number;
}

async function serverSocketPath(state: HudState, cli: HerdrCli): Promise<string | undefined> {
  state.reportedSocket ??= cli.serverStatus().then((status) => status.socket, () => null);
  return (await state.reportedSocket) ?? undefined;
}

/** Herdr's control socket. A process inside a pane is told where it is; every
 *  other process — orchd is never in a pane — asks herdr itself. */
async function herdrSocketPath(state: HudState, cli: HerdrCli): Promise<string | undefined> {
  return herdrEnvironmentPresent() ? process.env.HERDR_SOCKET_PATH : serverSocketPath(state, cli);
}

// ---- pane custom-status metadata ----

async function sendHerdrMetadata(state: HudState, cli: HerdrCli, paneId: string, customStatus: string): Promise<void> {
  const socketPath = await herdrSocketPath(state, cli);
  if (!socketPath) return;
  const request = {
    id: `${HERDR_METADATA_SOURCE}:${Date.now()}:${Math.random().toString(BASE36_RADIX).slice(2)}`,
    method: "pane.report_metadata",
    params: {
      pane_id: paneId,
      source: HERDR_METADATA_SOURCE,
      custom_status: customStatus,
      seq: state.metadataSeq += 1,
    },
  };
  await requestJsonLine(socketPath, request, PLEXER_TIMEOUTS.hudSocketMs);
}

/**
 * Builds the pane custom-status reporter. Returns a no-op-ish sink that only
 * emits when this process owns the herdr pane it would report against and the
 * derived status line actually changed.
 */
function createPaneStatusReporterInternal(here: Here, state: HudState, cli: HerdrCli, id: string | null, paneId: string | null, orchDir: OrchDir): (snapshot: PaneStatusSnapshot) => void {
  let lastCustomStatus: string | undefined;

  // Report only against the pane this process actually occupies right now: a
  // stale handle would paint someone else's pane with this agent's status.
  function reportablePane(): string | null {
    return paneId !== null && paneId === resolveHudPane(here, id, orchDir, "herdr") ? paneId : null;
  }

  function currentCustomStatus(snapshot: PaneStatusSnapshot): string | undefined {
    if (snapshot.state === "working" && snapshot.task) {
      return truncate(snapshot.task, CUSTOM_STATUS_MAX).slice(0, CUSTOM_STATUS_MAX);
    }
    if ((snapshot.state === "done" || snapshot.state === "idle") && snapshot.cost > 0) {
      return `$${snapshot.cost.toFixed(2)}`;
    }
    return undefined;
  }

  return (snapshot: PaneStatusSnapshot): void => {
    const pane = reportablePane();
    if (pane === null) return;
    const customStatus = currentCustomStatus(snapshot);
    if (!customStatus || customStatus === lastCustomStatus) return;
    lastCustomStatus = customStatus;
    void sendHerdrMetadata(state, cli, pane, customStatus);
  };
}

// ---- pane / tab label lookup (`herdr pane list`, `herdr tab list`) ----

function runHerdrJson(args: string[]): Promise<unknown> {
  return new Promise((resolve) => {
    try {
      execFile("herdr", args, { timeout: PLEXER_TIMEOUTS.hudMs }, (_error, stdout) => {
        try {
          const parsed: unknown = JSON.parse(String(stdout));
          resolve(parsed);
        } catch {
          resolve(undefined);
        }
      });
    } catch {
      resolve(undefined);
    }
  });
}

function findHerdrPane(panes: readonly HerdrPane[], handle: string): HerdrPane | undefined {
  return panes.find((pane) => pane.pane_id === handle);
}

function findPaneTab(tabs: readonly HerdrTab[], pane: HerdrPane | undefined): HerdrTab | undefined {
  return pane?.tab_id === undefined ? undefined : tabs.find((tab) => tab.tab_id === pane.tab_id);
}

/**
 * Reads this pane's (and its tab's) labels and hands them to `apply`. Returns
 * false when this process is not a herdr pane, so the caller can skip the
 * status write entirely; a lookup that fails leaves the previous labels in
 * place but still reports true.
 */
async function readPaneLabelsInternal(here: Here, id: string | null, apply: (labels: PaneLabels) => void, orchDir: OrchDir): Promise<boolean> {
  const handle = resolveHudPane(here, id, orchDir, "herdr");
  if (handle === null) return false;
  try {
    const [paneOutput, tabOutput] = await Promise.all([
      runHerdrJson(["pane", "list"]),
      runHerdrJson(["tab", "list"]),
    ]);
    const panes = herdrReply(paneListReplySchema).safeParse(paneOutput);
    const tabs = herdrReply(tabListReplySchema).safeParse(tabOutput);
    const pane = panes.success ? findHerdrPane(panes.data.panes, handle) : undefined;
    const tab = tabs.success ? findPaneTab(tabs.data.tabs, pane) : undefined;
    apply({
      label: pane?.label ?? null,
      tabLabel: tab?.label ?? null,
    });
  } catch {
    // best-effort
  }
  return true;
}

// ---- desktop notifications ----

function notifyInternal(event: BridgeNotifyEvent, { position, title_chars: titleChars }: NotificationSettings): void {
  const { title, body } = notificationText(event, { colorize: true, summaryChars: titleChars });
  try {
    execFile("herdr", ["notification", "show", title, "--body", body, "--sound", "request", "--position", position], () => {
      /* noop */
    });
  } catch {
    // best-effort
  }
}

interface HerdrHud extends PaneHudProvider {
  readPaneLabels: (here: Here, id: string | null, apply: (labels: PaneLabels) => void, orchDir: OrchDir) => Promise<boolean>;
  notify: (event: BridgeNotifyEvent, display: NotificationSettings) => void;
}

function createHerdrHud(cli: HerdrCli): HerdrHud {
  const state: HudState = { reportedSocket: undefined, metadataSeq: Date.now() * 1000 };
  return {
    ...hudPaneRoles("herdr"),
    createPaneStatusReporter: (here, id, paneId, orchDir) => createPaneStatusReporterInternal(here, state, cli, id, paneId, orchDir),
    readPaneLabels: (here, id, apply, orchDir) => readPaneLabelsInternal(here, id, apply, orchDir),
    notify: notifyInternal,
  };
}

export const herdrHud = createHerdrHud(herdrBackend.cli);

