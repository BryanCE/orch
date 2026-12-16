import { afterEach, describe, expect, test } from "bun:test";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { changePromptEntriesOn } from "../src/daemon/server/handlers/settings.ts";
import type { PromptChange } from "../src/protocol/shapes/reports.ts";
import { localContext, peerContext } from "./helpers/rpc-context.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { createServices } from "../src/services.ts";
import { machineFromProcess } from "../src/machine.ts";
import { rejection } from "./helpers/rejection.ts";

const dirs: string[] = [];
afterEach(() => { for (const dir of dirs.splice(0)) removeTempDir(dir); });

function setup() {
  const orchDir = tempOrchDir("orch-settings-prompt-");
  dirs.push(orchDir);
  writeSettingsFixture(orchDir, { fleet: { max_depth: 1 }, council: { rounds: 1 } });
  const services = createServices({ machine: machineFromProcess(), orchDir });
  const state = idleDaemonState(services, orchDir);
  return { orchDir, state };
}
function params(change: PromptChange, extra: { actorIsOperator?: boolean; actor?: string; host?: string | null } = {}) {
  return { host: extra.host ?? null, project: null, actorIsOperator: extra.actorIsOperator ?? true, actor: extra.actor, change };
}

describe("prompt-entries RPC", () => {
  test("add then list", async () => {
    const { state } = setup();
    const added = await changePromptEntriesOn(state, params({ kind: "add", entry: "Run the checks." }), localContext());
    expect(added.entries).toEqual(["Run the checks."]);
    const listed = await changePromptEntriesOn(state, params({ kind: "list" }), localContext());
    expect(listed.entries).toEqual(["Run the checks."]);
    expect(listed.file.kind).toBe("default");
  });
  test("remove keeps the other entry", async () => {
    const { state } = setup();
    await changePromptEntriesOn(state, params({ kind: "add", entry: "first" }), localContext());
    await changePromptEntriesOn(state, params({ kind: "add", entry: "second" }), localContext());
    const removed = await changePromptEntriesOn(state, params({ kind: "remove", position: 1 }), localContext());
    expect(removed.entries).toEqual(["second"]);
  });
  test("clear empties the level", async () => {
    const { state } = setup();
    await changePromptEntriesOn(state, params({ kind: "add", entry: "x" }), localContext());
    const cleared = await changePromptEntriesOn(state, params({ kind: "clear" }), localContext());
    expect(cleared.entries).toEqual([]);
  });
  test("set names a file", async () => {
    const { orchDir, state } = setup();
    writeFileSync(join(orchDir, "notes.md"), "One rule.\n");
    const answer = await changePromptEntriesOn(state, params({ kind: "set", value: join(orchDir, "notes.md"), base: null }), localContext());
    expect(answer.file.kind).toBe("named");
    expect(answer.file.path).toBe(join(orchDir, "notes.md"));
  });
  test("an agent may not write prompts", async () => {
    const { state } = setup();
    expect((await rejection(changePromptEntriesOn(state, params({ kind: "add", entry: "x" }, { actorIsOperator: false, actor: "agent-a" }), localContext()))).message).toContain("operator-only for an agent");
  });
  test("a linked host cannot chain", async () => {
    const { state } = setup();
    expect((await rejection(changePromptEntriesOn(state, params({ kind: "list" }, { host: "lab" }), peerContext()))).message).toContain("cannot ask this one to reach lab");
  });
});
