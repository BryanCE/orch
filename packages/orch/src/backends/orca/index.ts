import type { AgentId } from "../../types/agent-place.ts";
import type { StdioKind } from "../../types/form.ts";
import { z } from "zod";
import { callerOrcaPaneKey, currentOrcaTerminal, ORCA_PANE_KEY } from "./detect.ts";
import { AgentGoneError } from "../../control/agent-gone.ts";
import { environmentStamp } from "../../shared/environment.ts";
import { agentLaunchEnv } from "../../policy/spawner.ts";
import { pidStampedWith } from "../../process-identity.ts";
import { LocalProcessRole, placedShellPid } from "../process.ts";
import { binaryOnPath, shellLine, shellQuote } from "../../util.ts";
import { isAgentId } from "../../shared/agent-id.ts";
import { hostOs } from "../../host.ts";
import { OrcaCommandError, GONE_HANDLE_CODES, ORCA_INPUT_RETRY, createOrcaCli, orcaBinary, type OrcaCli, type OrcaExecutor, type OrcaTerminal } from "./cli.ts";
import { launchProgram } from "../backend.ts";
import { shellCommand } from "../../shared/shell.ts";
import { placeCommand } from "../command-placement.ts";
import type { AgentInputRole } from "../../types/backend.ts";
import type { AgentNamingRole, Backend, BackendGroupLayout, BackendId, BackendSpawnOpts, BackendTarget, CommandPlacementRole, CreatedGroup, EnvironmentIdentityRole, ForegroundRole, GroupHomeRole, GroupLayoutRole, LabelRole, MoveRequest, PlacementInventoryRole, PlacementRole, ScreenRole, ServerInfoRole, SpaceHomeRole, VersionRole } from "../../types/backend.ts";
import type { BackendGroup } from "../../protocol/shapes/spawn.ts";
import type { AgentAdapter, Prerequisite } from "../../types/adapter.ts";
import type { Machine } from "../../machine.ts";

/** Handle owned by one Orca terminal: the runtime-scoped `handle` string. */
type OrcaHandle = string;

/** Injected command runner for hermetic provider tests. */
interface OrcaBackendDeps {
  readonly executor?: OrcaExecutor;
}

/** Offset from an uppercase ASCII letter to its control code. */
const CONTROL_CODE_OFFSET = 96;

const ORCA_BACKEND: BackendId = "orca";
/** The oldest Orca this integration speaks to. */
const SUPPORTED_ORCA = ">=1.4.0";
/** Orca has no environment-specific blocked event to stamp. */
const ORCA_ENVIRONMENT_STAMP = environmentStamp({ labels: false, blockedEvent: null });

const terminalCreateSchema = z.object({ handle: z.string(), tabId: z.string() });
const terminalSplitSchema = z.object({ handle: z.string() });
const terminalReadSchema = z.object({ tail: z.array(z.string()) });

function worktreeSelector(workspace: string | undefined, cwd: string): string {
  return workspace === undefined ? `path:${cwd}` : `id:${workspace}`;
}

async function reportGoneHandle(handle: OrcaHandle, deliver: () => Promise<void>): Promise<void> {
  try {
    await deliver();
  } catch (error: unknown) {
    if (error instanceof OrcaCommandError && error.code !== null && GONE_HANDLE_CODES.has(error.code)) {
      throw new AgentGoneError(handle, `orca reports ${error.code}`);
    }
    throw error;
  }
}

/** A terminal opens where Orca says, and a split where its parent sits, so the line itself goes to the agent's directory. */
function launchLine(cwd: string, env: Readonly<Record<string, string>>, command: string): string {
  return ["cd", shellQuote(cwd), "&&", "env", ...Object.entries(env).map(([key, value]) => `${key}=${shellQuote(value)}`), command].join(" ");
}

/** tmux key names orch sends, as the bytes Orca's pty reads. */
const KEY_BYTES: Readonly<Record<string, string>> = {
  Escape: "\x1b",
  Enter: "\r",
  Tab: "\t",
  BSpace: "\x7f",
  Up: "\x1b[A",
  Down: "\x1b[B",
  Right: "\x1b[C",
  Left: "\x1b[D",
};

function keyBytes(key: string): string {
  const named = KEY_BYTES[key];
  if (named !== undefined) return named;
  const letter = /^C-(?<letter>[a-z])$/.exec(key)?.groups?.letter;
  if (letter !== undefined) return String.fromCharCode(letter.charCodeAt(0) - CONTROL_CODE_OFFSET);
  return key;
}

/** Backend for terminals managed by Orca. */
export class OrcaBackend implements Backend<OrcaHandle> {
  readonly id = ORCA_BACKEND;
  readonly offers: readonly StdioKind[] = ["terminal"];
  readonly install: Prerequisite = { docsUrl: "https://github.com/stablyai/orca#install" };
  readonly cli: OrcaCli;
  readonly process = new LocalProcessRole<OrcaHandle>(placedShellPid(() => this.foreground));

  constructor(deps: OrcaBackendDeps = {}) {
    this.cli = createOrcaCli(deps.executor);
  }

  readonly identity: EnvironmentIdentityRole = {
    current: (id: string | null): AgentId | null => {
      if (callerOrcaPaneKey() === undefined) return null;
      return isAgentId(id) ? id : null;
    },
  };
  // Orca terminals are directly addressed by their native handle.
  readonly handleLookup: null = null;
  // Orca keeps no logs orch owns.
  readonly logPruning: null = null;
  readonly versionInfo: VersionRole = {
    installed: (): Promise<string | null> => this.cli.version(),
    supported: (): string => SUPPORTED_ORCA,
  };
  readonly serverInfo: ServerInfoRole = {
    running: async () => {
      const status = await this.cli.serverStatus();
      return status.running ? { version: status.version, compatible: null } : null;
    },
  };

  readonly agentInput: AgentInputRole<OrcaHandle> = {
    shell: "posix",
    submit: (handle: OrcaHandle, text: string): Promise<void> =>
      reportGoneHandle(handle, () => this.cli.ack(["terminal", "send", "--terminal", handle, "--text", text, "--enter"], undefined, ORCA_INPUT_RETRY)),
    sendKeys: (handle: OrcaHandle, keys: readonly string[]): Promise<void> => {
      if (keys.length === 1 && keys[0] === "C-c") {
        return reportGoneHandle(handle, () => this.cli.ack(["terminal", "send", "--terminal", handle, "--interrupt"], undefined, ORCA_INPUT_RETRY));
      }
      const text = keys.map(keyBytes).join("");
      return reportGoneHandle(handle, () => this.cli.ack(["terminal", "send", "--terminal", handle, "--text", text], undefined, ORCA_INPUT_RETRY));
    },
    focus: (handle: OrcaHandle): Promise<void> =>
      reportGoneHandle(handle, () => this.cli.ack(["terminal", "switch", "--terminal", handle])),
  };

  // A shell sits under the harness in its place: a relaunch is typed at it.
  readonly relaunching = null;
  readonly foreground: ForegroundRole<OrcaHandle> = {
    read: async (handle) => {
      const row = await this.terminal(handle);
      const shellPid = pidStampedWith(ORCA_PANE_KEY, `${row.tabId}:${row.leafId}`);
      return { shellPid, foregroundPid: null, processes: [] };
    },
  };

  readonly placement: PlacementRole<OrcaHandle> = {
    open: async (request) => {
      if (typeof request.targetHandle === "string") return { handle: await this.split(request.targetHandle, request.split) };
      if (request.group !== undefined) {
        const row = (await this.cli.terminals()).find((terminal) => terminal.tabId === request.group);
        if (!row) throw new AgentGoneError(request.group, "orca tab is not listed");
        return { handle: await this.split(row.handle, request.split) };
      }
      // Orca has no create-time env flag; spawn types env assignments into the shell.
      const result = await this.cli.json(["terminal", "create", "--worktree", worktreeSelector(request.workspace, request.cwd)], terminalCreateSchema);
      return { handle: result.handle };
    },
    close: async (handle) => {
      try { await this.cli.ack(["terminal", "close", "--terminal", handle]); } catch { /* best effort */ }
    },
  };

  /** Orca opens no terminal with a command, so the line is typed into its shell the
   *  way an agent's launch is. A terminal this opened is closed again when that fails. */
  readonly commandPlacement: CommandPlacementRole<OrcaHandle> = {
    open: (request) => placeCommand(request, this.placement, (handle, command) =>
      this.agentInput.submit(handle, launchLine(command.cwd, command.env ?? {}, shellLine(command.command)))),
  };
  readonly placementInventory: PlacementInventoryRole<OrcaHandle> = {
    current: async () => {
      const row = await currentOrcaTerminal(this.cli);
      return row ? { handle: row.handle, workspace: row.worktreeId, group: row.tabId } : null;
    },
    list: async (): Promise<readonly BackendTarget<OrcaHandle>[]> => (await this.cli.terminals()).map((terminal) => ({
      handle: terminal.handle,
      workspace: terminal.worktreeId,
      group: terminal.tabId,
      groupLabel: terminal.title,
      name: terminal.title,
      agent: null,
      focused: false,
      sessionPath: null,
    })),
    coordinateOf: async (handle) => (await this.cli.terminals()).find((terminal) => terminal.handle === handle)?.worktreeId ?? null,
  };

  readonly screen: ScreenRole<OrcaHandle> = {
    read: async (handle, lines) => {
      const result = await this.cli.json(["terminal", "read", "--terminal", handle, "--screen"], terminalReadSchema);
      return (lines > 0 ? result.tail.slice(-lines) : []).join("\n");
    },
  };
  // Orca has no zoom role in its terminal CLI.
  readonly zooming = null;
  readonly labeling: LabelRole<OrcaHandle> = { setLabel: (handle, name) => this.cli.ack(["terminal", "rename", "--terminal", handle, "--title", name]) };
  // Orca has no separate agent name operation.
  readonly agentNaming: AgentNamingRole<OrcaHandle> | null = null;

  readonly groupHome: GroupHomeRole<OrcaHandle> = {
    list: async () => {
      const groups = new Map<string, OrcaTerminal[]>();
      for (const row of await this.cli.terminals()) {
        const rows = groups.get(row.tabId);
        if (rows) rows.push(row);
        else groups.set(row.tabId, [row]);
      }
      return [...groups.values()].map((rows) => this.groupFromRows(rows));
    },
    create: async (request): Promise<CreatedGroup<OrcaHandle>> => {
      const args = ["terminal", "create", "--worktree", worktreeSelector(request.workspace, request.cwd)];
      if (request.label) args.push("--title", request.label);
      const result = await this.cli.json(args, terminalCreateSchema);
      const rows = (await this.cli.terminals()).filter((row) => row.tabId === result.tabId);
      return { group: this.groupFromRows(rows), rootHandle: result.handle };
    },
    rename: async (coordinate, label) => {
      await this.cli.ack(["terminal", "rename", "--terminal", (await this.tabTerminal(coordinate)).handle, "--title", label]);
    },
    close: (coordinate) => this.cli.ack(["terminal", "close", "--tab", coordinate]),
    focus: async (coordinate) => {
      await this.cli.ack(["terminal", "switch", "--terminal", (await this.tabTerminal(coordinate)).handle]);
    },
    move: (_request: MoveRequest<OrcaHandle>): Promise<void> => Promise.reject(new Error("orca cannot move a terminal between tabs")),
  };

  readonly groupLayout: GroupLayoutRole<OrcaHandle> = {
    read: async (group): Promise<BackendGroupLayout<OrcaHandle>> => {
      const rows = (await this.cli.terminals()).filter((terminal) => terminal.tabId === group);
      if (!rows.length) throw new Error(`no terminals on tab ${group}`);
      // Orca reports no cell geometry over the CLI; equal rects keep the tiling planner honest about count only.
      return {
        group,
        placements: rows.map((row, index) => ({ handle: row.handle, rect: { x: 0, y: index, width: 1, height: 1 } })),
      };
    },
  };

  // Orca has no folder-workspace verb on its CLI; a space has no Orca home.
  readonly spaceHome: SpaceHomeRole<OrcaHandle> | null = null;

  isAvailable(getenv: Machine["getenv"]): boolean {
    return binaryOnPath(orcaBinary(hostOs()), getenv);
  }

  isInsideSession(): boolean {
    return callerOrcaPaneKey() !== undefined;
  }

  async spawn(adapter: AgentAdapter, opts: BackendSpawnOpts): Promise<OrcaHandle> {
    const command = shellCommand("posix", launchProgram(adapter, opts));
    const cwd = opts.cwd ?? process.cwd();
    const env = agentLaunchEnv(opts, ORCA_ENVIRONMENT_STAMP);
    const adopted = typeof opts.intoHandle === "string" ? opts.intoHandle : null;
    const handle = adopted ?? (await this.placement.open({
      cwd,
      workspace: opts.workspace,
      group: opts.group,
      split: opts.split,
      targetHandle: typeof opts.targetHandle === "string" ? opts.targetHandle : undefined,
      env,
    })).handle;
    try {
      // The pane shell is POSIX today; a Windows Orca host is a later adapter decision.
      await this.agentInput.submit(handle, launchLine(cwd, env, command));
    } catch (error: unknown) {
      if (adopted === null) await this.placement.close(handle);
      throw error;
    }
    return handle;
  }

  private async split(handle: OrcaHandle, split: "down" | "right" | undefined): Promise<OrcaHandle> {
    const direction = split === "right" ? "horizontal" : "vertical";
    return (await this.cli.json(["terminal", "split", "--terminal", handle, "--direction", direction], terminalSplitSchema)).handle;
  }

  private async terminal(handle: OrcaHandle): Promise<OrcaTerminal> {
    const row = (await this.cli.terminals()).find((terminal) => terminal.handle === handle);
    if (!row) throw new AgentGoneError(handle, "orca terminal is not listed");
    return row;
  }

  /** A terminal of one tab: Orca addresses a tab's title and focus through one of its terminals. */
  private async tabTerminal(tab: string): Promise<OrcaTerminal> {
    const row = (await this.cli.terminals()).find((terminal) => terminal.tabId === tab);
    if (!row) throw new AgentGoneError(tab, "orca tab is not listed");
    return row;
  }

  private groupFromRows(rows: readonly OrcaTerminal[]): BackendGroup {
    const first = rows[0];
    if (!first) throw new Error("orca tab has no terminals");
    return {
      id: first.tabId,
      label: first.title,
      workspace: first.worktreeId,
      focused: false,
      number: null,
      placementCount: rows.length,
      status: null,
    };
  }
}

/** Shared Orca backend instance. */
export const orcaBackend = new OrcaBackend();
