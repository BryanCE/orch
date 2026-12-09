import { afterEach, describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { fileSettingsManager } from "../src/settings/manager.ts";
import { writeSettings } from "../src/daemon/server/handlers/settings.ts";
import { hostIdFrom } from "../src/host.ts";
import { idleDaemonState } from "./helpers/daemon-state.ts";
import { removeTempDir, tempOrchDir } from "./helpers/tempdir.ts";
import { writeSettingsFixture } from "./helpers/settings.ts";
import { createServices } from "../src/services.ts";

const dirs: string[] = [];
afterEach(() => { for (const dir of dirs.splice(0)) removeTempDir(dir); });

function setup() {
  const orchDir = tempOrchDir("orch-settings-write-");
  dirs.push(orchDir);
  const file = writeSettingsFixture(orchDir, { fleet: { max_depth: 1 }, council: { rounds: 1 } });
  const services = createServices({ orchDir });
  const state = idleDaemonState(services, orchDir);
  return { orchDir, file, state, base: readFileSync(file, "utf8") };
}
function nextText(base: string, key: "fleet" | "council" | "grants", leaf: string, value: unknown): string {
  const parsed: unknown = JSON.parse(base);
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) throw new Error("bad fixture");
  const root = parsed as Record<string, unknown>;
  const section = root[key];
  if (typeof section !== "object" || section === null || Array.isArray(section)) throw new Error("bad section");
  return JSON.stringify({ ...root, [key]: { ...section, [leaf]: value } });
}
function contextFor(screens: ReturnType<typeof idleDaemonState>["held"]) { return { transport: "unix" as const, screens }; }
function peerContextFor(screens: ReturnType<typeof idleDaemonState>["held"]) { return { ...contextFor(screens), peer: hostIdFrom("host0001") }; }

describe("settings-write RPC", () => {
  test("peer write lands", async () => {
    const { orchDir, state, base } = setup();
    await writeSettings(state, { host: null, project: null, actorIsOperator: false, base, next: nextText(base, "fleet", "max_depth", 4) }, peerContextFor(state.held));
    expect(fileSettingsManager(orchDir).current().fleet.max_depth).toBe(4);
  });
  test("peer cannot change grant approval settings", async () => {
    const { file, state, base } = setup();
    await expect(writeSettings(state, { host: null, project: null, actorIsOperator: false, base, next: nextText(base, "grants", "key_name", "new") }, peerContextFor(state.held))).rejects.toThrow("changes how this host approves grants");
    expect(readFileSync(file, "utf8")).toBe(base);
  });
  test("concurrent different-key writes retain both", async () => {
    const { orchDir, state, base } = setup();
    const params = (next: string) => ({ host: null, project: null, actorIsOperator: false, base, next });
    await writeSettings(state, params(nextText(base, "fleet", "max_depth", 4)), peerContextFor(state.held));
    await writeSettings(state, params(nextText(base, "council", "rounds", 5)), peerContextFor(state.held));
    const current = fileSettingsManager(orchDir).current();
    expect(current.fleet.max_depth).toBe(4);
    expect(current.council.rounds).toBe(5);
  });
  test("linked host writes require operator", async () => {
    const { state, base } = setup();
    await expect(writeSettings(state, { host: "lab", project: null, actorIsOperator: false, base, next: base }, contextFor(state.held))).rejects.toThrow("only the human reads or writes lab's settings");
  });
  test("operator write returns changed text", async () => {
    const { state, base } = setup();
    const answer = await writeSettings(state, { host: null, project: null, actorIsOperator: true, base, next: nextText(base, "fleet", "max_depth", 7) }, contextFor(state.held));
    expect(answer.text).toContain('"max_depth":7');
    expect(answer.host).toBeNull();
  });
});
