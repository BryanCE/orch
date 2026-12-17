import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettings } from "../src/daemon/server/handlers/settings.ts";
import { localContext, peerContext } from "./helpers/rpc-context.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { createServices } from "../src/services.ts";
import { machineFromProcess } from "../src/machine.ts";
import { isRecord } from "../src/util.ts";
import { rejection } from "./helpers/rejection.ts";

const dirs: string[] = [];
afterEach(() => { for (const dir of dirs.splice(0)) removeTempDir(dir); });

function setup() {
  const orchDir = tempOrchDir("orch-settings-write-");
  dirs.push(orchDir);
  const file = writeSettingsFixture(orchDir, { fleet: { max_depth: 1 }, council: { rounds: 1 } });
  const services = createServices({ machine: machineFromProcess(), orchDir });
  const state = idleDaemonState(services, orchDir);
  return { orchDir, file, state, base: readFileSync(file, "utf8") };
}
function nextText(base: string, key: "fleet" | "council" | "grants", leaf: string, value: unknown): string {
  const parsed: unknown = JSON.parse(base);
  if (!isRecord(parsed)) throw new Error("bad fixture");
  const section = parsed[key] ?? {};
  if (!isRecord(section)) throw new Error("bad section");
  return JSON.stringify({ ...parsed, [key]: { ...section, [leaf]: value } });
}

describe("settings-write RPC", () => {
  test("peer write lands", async () => {
    const { orchDir, state, base } = setup();
    await writeSettings(state, { host: null, project: null, actorIsOperator: false, base, next: nextText(base, "fleet", "max_depth", 4) }, peerContext());
    expect(fileSettingsManager(orchDir, Date.now).current().fleet.max_depth).toBe(4);
  });
  test("peer cannot change grant approval settings", async () => {
    const { file, state, base } = setup();
    expect((await rejection(writeSettings(state, { host: null, project: null, actorIsOperator: false, base, next: nextText(base, "grants", "key_name", "new") }, peerContext()))).message).toContain("changes how this host approves grants");
    expect(readFileSync(file, "utf8")).toBe(base);
  });
  test("concurrent different-key writes retain both", async () => {
    const { orchDir, state, base } = setup();
    const params = (next: string) => ({ host: null, project: null, actorIsOperator: false, base, next });
    await writeSettings(state, params(nextText(base, "fleet", "max_depth", 4)), peerContext());
    await writeSettings(state, params(nextText(base, "council", "rounds", 5)), peerContext());
    const current = fileSettingsManager(orchDir, Date.now).current();
    expect(current.fleet.max_depth).toBe(4);
    expect(current.council.rounds).toBe(5);
  });
  test("linked host writes require operator", async () => {
    const { state, base } = setup();
    expect((await rejection(writeSettings(state, { host: "lab", project: null, actorIsOperator: false, base, next: base }, localContext()))).message).toContain("only the human reads or writes lab's settings");
  });
  test("operator write returns changed text", async () => {
    const { state, base } = setup();
    const answer = await writeSettings(state, { host: null, project: null, actorIsOperator: true, base, next: nextText(base, "fleet", "max_depth", 7) }, localContext());
    expect(answer.text).toContain('"max_depth": 7');
    expect(answer.host).toBeNull();
  });
});
