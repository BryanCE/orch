import { describe, expect, test } from "bun:test";
import { z } from "zod";
import { hostOs } from "../src/host.ts";
import {
  OrcaCommandError,
  orcaBinary,
  createOrcaCli,
  type OrcaExecutor,
} from "../src/backends/orca/cli.ts";
import { answering } from "./helpers/answering.ts";
import { rejection } from "./helpers/rejection.ts";

const terminal = {
  handle: "term-1",
  ptyId: "pty-1",
  worktreeId: "repo::/x",
  worktreePath: "/x",
  branch: "main",
  tabId: "tab-1",
  leafId: "leaf-1",
  title: "shell",
  connected: true,
  writable: true,
  lastOutputAt: 123,
};

function fakeCli(
  result: unknown,
  calls: { command: string; args: string[] }[] = [],
): { cli: ReturnType<typeof createOrcaCli>; calls: { command: string; args: string[] }[] } {
  const executor: OrcaExecutor = answering((command: string, args: string[]) => {
    calls.push({ command, args: [...args] });
    return JSON.stringify({ id: "request-1", ok: true, result });
  });
  return { cli: createOrcaCli(executor), calls };
}

describe("Orca CLI", () => {
  test("terminals lists rows with JSON", async () => {
    const { cli, calls } = fakeCli({ terminals: [terminal] });

    expect(await cli.terminals()).toEqual([terminal]);
    expect(calls[0]).toEqual({ command: orcaBinary(hostOs()), args: ["terminal", "list", "--json"] });
  });

  test("terminals passes a worktree selector", async () => {
    const { cli, calls } = fakeCli({ terminals: [terminal] });

    await cli.terminals("path:/x");
    expect(calls[0]?.args).toEqual(["terminal", "list", "--worktree", "path:/x", "--json"]);
  });

  test("ack surfaces gone handle error codes", async () => {
    const executor: OrcaExecutor = answering(() => JSON.stringify({
      id: "request-1",
      ok: false,
      error: { code: "terminal_handle_stale", message: "terminal is gone" },
    }));
    const cli = createOrcaCli(executor);

    expect(await rejection(cli.ack(["terminal", "send"]))).toBeInstanceOf(OrcaCommandError);
    const error = await rejection(cli.ack(["terminal", "send"]));
    expect(error).toBeInstanceOf(OrcaCommandError);
    expect(error instanceof OrcaCommandError ? error.code : "unexpected").toBe("terminal_handle_stale");
  });

  test("json rejects a wrong result shape with a null code", async () => {
    const { cli } = fakeCli({ answer: true });

    expect(await rejection(cli.json(["status"], z.object({ required: z.string() })))).toBeInstanceOf(OrcaCommandError);
    const error = await rejection(cli.json(["status"], z.object({ required: z.string() })));
    expect(error).toBeInstanceOf(OrcaCommandError);
    expect(error instanceof OrcaCommandError ? error.code : "unexpected").toBeNull();
  });

  test("serverStatus reads the app version", async () => {
    const { cli } = fakeCli({ appVersion: "1.4.200" });

    expect(await cli.serverStatus()).toEqual({ running: true, version: "1.4.200" });
  });

  test("serverStatus reports a down server when the status command cannot connect", async () => {
    const executor: OrcaExecutor = answering(() => { throw new Error("connect failed"); });
    const cli = createOrcaCli(executor);

    expect(await cli.serverStatus()).toEqual({ running: false, version: null });
  });

  test("uses the Orca IDE binary on Linux", () => {
    expect(orcaBinary("linux")).toBe("orca-ide");
    expect(orcaBinary("windows")).toBe("orca");
    expect(orcaBinary("darwin")).toBe("orca");
  });
});
