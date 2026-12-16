import { afterEach, describe, expect, test } from "bun:test";
import { HeadlessBackend } from "../src/backends/headless/index.ts";
import { HerdrBackend } from "../src/backends/herdr/index.ts";
import { TmuxBackend } from "../src/backends/tmux/index.ts";
import { LocalProcessRole, signalOtherProcess } from "../src/backends/process.ts";
import { observedHere } from "../src/local-process.ts";
import { rejection } from "./helpers/rejection.ts";

const children: number[] = [];

afterEach(() => {
  for (const pid of children.splice(0)) {
    try { process.kill(pid, "SIGKILL"); } catch { /* already gone */ }
  }
});

describe("ProcessRole", () => {
  test.each([
    ["headless", () => new HeadlessBackend()],
    ["herdr", () => new HerdrBackend()],
    ["tmux", () => new TmuxBackend()],
  ])("%s provider records pid and start token and safely kills it", async (_name, makeBackend) => {
    const backend = makeBackend();
    const started = backend.process.start({ argv: [process.execPath, "-e", "setTimeout(() => {}, 10000)"] });
    children.push(started.pid);
    expect(started.startToken.length).toBeGreaterThan(0);
    expect(backend.process.state(started)).toBe("alive");
    backend.process.kill(started, "SIGTERM");
    for (let attempt = 0; attempt < 20 && backend.process.state(started) === "alive"; attempt++) await Bun.sleep(25);
    expect(backend.process.state(started)).not.toBe("alive");
  });

  test("reports replaced when a pid is reused by a different process token", () => {
    let token = "first";
    const role = new LocalProcessRole(() => 41, {
      isAlive: () => true,
      startToken: () => token,
      spawn: () => ({ ...observedHere(41, "first"), startToken: "first" }),
      signal: () => undefined,
    });
    const started = role.start({ argv: ["ignored"] });
    token = "second";
    expect(role.state(started)).toBe("replaced");
    expect(() => role.kill(started, "SIGTERM")).toThrow(/replaced/);
  });

  test("running returns the process identity for a resolved handle", async () => {
    const role = new LocalProcessRole(
      (handle: string) => handle === "agent" ? 42 : null,
      { startToken: () => "instance-token" },
    );
    expect(await role.running("agent")).toEqual(observedHere(42, "instance-token"));
  });

  test("running throws when the environment reports no process", async () => {
    const role = new LocalProcessRole<string>(() => null);
    expect((await rejection(role.running("missing"))).message).toMatch(/reports no process/);
  });

  test("running records a null token when the OS cannot provide one", async () => {
    const role = new LocalProcessRole<string>(() => 42, { startToken: () => undefined });
    expect(await role.running("agent")).toEqual(observedHere(42, null));
  });

  test("the default signal refuses orch's own process and its parent", () => {
    expect(() => signalOtherProcess(observedHere(process.pid, null), "SIGTERM")).toThrow(/orch is running in it/);
    expect(() => signalOtherProcess(observedHere(process.ppid, null), "SIGTERM")).toThrow(/orch is running in it/);
  });

  test("kill signals a live record that carries no start token", () => {
    const signalled: number[] = [];
    const role = new LocalProcessRole(() => 41, { isAlive: () => true, startToken: () => "now", signal: (target) => { signalled.push(target.pid); } });
    role.kill(observedHere(41, null), "SIGTERM");
    expect(signalled).toEqual([41]);
  });
});
