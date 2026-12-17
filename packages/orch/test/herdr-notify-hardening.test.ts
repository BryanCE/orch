import { afterAll, describe, expect, test } from "bun:test";
import { SETTINGS_DEFAULTS } from "../src/settings/schema.ts";
import { fakeAdapter as makeFakeAdapter } from "./helpers/adapter.ts";
import { createHerdrCli, type HerdrExecutor } from "../src/backends/herdr/cli.ts";
import { PLEXER_TIMEOUTS } from "../src/config.ts";
import type { NotifyEvent } from "../src/protocol/notify.ts";
import { testServices } from "./helpers/services.ts";
import { tempOrchDir } from "./helpers/tempdir.ts";
import { answering } from "./helpers/answering.ts";

// Inject the CLI runner per backend instance so this suite's fake cannot leak to
// another suite; real argv building, parsing, and error wrapping stay under test.
const herdrArgv: string[][] = [];
const launched = new Set<string>();

/** A pane runs its shell until the launch line lands, then the harness owns the
 *  terminal - the transition spawn verifies before calling a launch done. */
function paneProcessInfo(pane: string): string {
  const running = launched.has(pane);
  return JSON.stringify({ result: { process_info: {
    shell_pid: 100,
    foreground_process_group_id: running ? 200 : 100,
    foreground_processes: [{ name: running ? "pi" : "bash" }],
  } } });
}

const fakeExecutor: HerdrExecutor = answering((_command: string, args: string[]) => {
  herdrArgv.push([...args]);
  const [command, subcommand] = args;
  if (command === "pane" && subcommand === "process-info") return paneProcessInfo(args[3] ?? "");
  if (command === "pane" && subcommand === "list") return JSON.stringify({ panes: [{ pane_id: "w6:p9", workspace_id: "ws-test" }] });
  if (command === "agent" && subcommand === "list") return JSON.stringify({ agents: [] });
  if (command === "tab" && subcommand === "list") return JSON.stringify({ tabs: [] });
  if (command === "api" && subcommand === "snapshot") return JSON.stringify({ snapshot: { workspaces: [], layouts: [] } });
  if (command === "tab" && subcommand === "create") {
    return JSON.stringify({ tab: { tab_id: "t6", workspace_id: "ws-test" }, root_pane: { pane_id: "w6:p10" } });
  }
  if (command === "pane" && subcommand === "split") return JSON.stringify({ pane: { pane_id: "w6:p10" } });
  if (command === "pane" && subcommand === "run") launched.add(args[2] ?? "");
  // Every mutation answers with an empty body, never JSON.
  return "";
});

/** The last call herdr received for one command, so an assertion names what it
 *  means instead of counting backwards past the launch checks. */
function lastCall(command: string, subcommand: string): string[] | undefined {
  return herdrArgv.filter((args) => args[0] === command && args[1] === subcommand).at(-1);
}

// Spawn splits a caller pane when one exists, so the real one must not leak in
// when this suite is run from inside herdr.
const callerPane = process.env.HERDR_PANE_ID;
delete process.env.HERDR_PANE_ID;

import { HerdrBackend } from "../src/backends/herdr/index.ts";
import { TEST_HOST } from "./helpers/host.ts";
const { emitAndNotify } = await import("../src/daemon/server/events.ts");
const { notificationText } = await import("../src/notify/format.ts");

// Arguments that would be mangled by a shell round-trip: spaces, quotes and a
// variable that must NOT expand. herdr quotes for the target shell itself, so
// orch hands them over raw and one entry each.
const adapter = makeFakeAdapter({
  interactiveArgv: () => ["printf", 'quoted "value" spaces $HOME'],
});

type TransitionEvent = Extract<NotifyEvent, { type: "transition" }>;

function event(overrides: Partial<TransitionEvent> = {}): NotifyEvent {
  const base: TransitionEvent = { host: TEST_HOST,
    key: "p9",
    agent: null,
    tab: null,
    model: null,
    type: "transition",
    oldState: "working",
    newState: "done",
    ts: "2026-01-01T00:00:00.000Z",
  };
  return { ...base, ...overrides };
}

afterAll(() => {
  if (callerPane === undefined) delete process.env.HERDR_PANE_ID;
  else process.env.HERDR_PANE_ID = callerPane;
});

describe("herdr and notification hardening", () => {
  test("uses a non-empty agent name and preserves shell command as one argv value", async () => {
    const backend = new HerdrBackend(createHerdrCli(fakeExecutor));
    const handle = await backend.spawn(adapter, { project: "/fleet/project", form: "tui", cwd: "/tmp/work dir", workspace: "ws-test", key: "  ", orchDir: tempOrchDir("herdr-hardening-") });

    expect(handle).toBe("w6:p10");
    expect(lastCall("pane", "rename")).toEqual(["pane", "rename", "w6:p10", "pi-agent"]);
    // Canonical herdr launch: herdr selects the harness executable from --kind and
    // appends what follows `--`, so orch sends ARGUMENTS only — never the binary.
    // Each argument stays one argv entry, unquoted: herdr applies the target
    // shell's quoting itself, and pre-quoting here would export the quotes.
    expect(lastCall("agent", "start")).toEqual([
      "agent", "start", "pi-agent", "--kind", "pi", "--pane", "w6:p10", "--timeout", String(PLEXER_TIMEOUTS.agentStartMs),
      "--", 'quoted "value" spaces $HOME',
    ]);
    expect(lastCall("tab", "create")).toContain("/tmp/work dir");
    expect(lastCall("tab", "create")).toContain("ORCH_PROJECT=/fleet/project");
  });

  test("falls back to a valid name when the identity key contains herdr-invalid separators", async () => {
    // A NEGATIVE case: orch never mints a key like this, and the pane namer must
    // still produce a name herdr accepts rather than passing separators through.
    // What is asserted is the GRAMMAR, not a particular stripped value - the
    // namer no longer splits on "~" (A1: the key IS the minted id, so there is
    // no component to keep), it normalizes whatever it is handed.
    await new HerdrBackend(createHerdrCli(fakeExecutor)).spawn(adapter, { project: "/fleet/project", form: "tui", workspace: "ws-test", key: "herdr~ws-test~ABC_123", orchDir: tempOrchDir("herdr-hardening-") });
    const name = lastCall("pane", "rename")?.[3] ?? "";
    expect(name).toMatch(/^[a-z][a-z0-9_-]{0,31}$/);
    expect(name).not.toContain("~");
    expect(name.length).toBeLessThanOrEqual(32);
  });

  test("nameless notifications use a space label, never a bare pane key", () => {
    const title = notificationText(event(), { colorize: false, summaryChars: SETTINGS_DEFAULTS.notification.title_chars }).title;
    expect(title).toContain("[space]");
    expect(title).not.toContain("[space] p9:");

    let emitted: NotifyEvent | undefined;
    emitAndNotify((value) => { emitted = value; }, [], event(), undefined, testServices({ orchDir: tempOrchDir("herdr-hardening-"), settings: null }).settings, undefined, (name) => process.env[name]);
    expect(emitted?.space).toBe("space");
    expect(emitted?.agent).toBe("space/agent-p9");
    expect(emitted?.agent).not.toContain("p9:");
  });
});
