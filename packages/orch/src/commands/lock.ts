import { spawn } from "node:child_process";
import { MS_PER_SECOND } from "../units.ts";
import { hostOs } from "../host.ts";
import { HELD_LOCKS_ENV, heldPatterns } from "../policy/command-gate.ts";
import { askDaemon, readRpc } from "./daemon.ts";
import { whoAmI } from "./self.ts";
import { die } from "./target.ts";
import { parseCommand } from "./registry.ts";
import { usageError } from "../cli/usage.ts";
import type { Services } from "../types/services.ts";
import type { ParamsOf, ResultOf } from "../protocol/methods.ts";

/** Exit code for a command that could not be started. */
const EXIT_COMMAND_NOT_FOUND = 127;
/** Base exit code used when a child process ends from a signal. */
const EXIT_SIGNAL_BASE = 128;

/** Ends the command when orchd's reply is final, else names what orchd answered; returns the patterns this process now holds. */
function settleLock(verdict: ResultOf<"command-lock">): string[] {
  if (verdict.verdict === "run") {
    if (verdict.patterns.length) process.stdout.write(`orch lock: holding "${verdict.patterns.join('", "')}".\n`);
    return verdict.patterns;
  }
  if (verdict.verdict === "gave-up") {
    die(`orch lock: gave up on "${verdict.pattern}" after ${Math.round(verdict.waitedMs / MS_PER_SECOND)}s (timeouts.lock_wait_ms); ${verdict.holder} still holds it. The command did not run.\nDo your other work first, then run the same command again. Stop and report only when no other work is left.`);
  }
  die(`orch lock: orchd still reports a wait on "${verdict.pattern}" after a held request.`);
}

/** Ask orchd once; on a wait, hold one request until the command may run or the wait limit has passed. Returns the patterns this process now holds. */
async function awaitLock(services: Services, params: Omit<ParamsOf<"command-lock">, "hold">): Promise<string[]> {
  const verdict = await readRpc(services, "command-lock", { ...params, hold: false });
  if (verdict.verdict !== "wait") return settleLock(verdict);
  process.stdout.write(`orch lock: waiting for "${verdict.pattern}", held by ${verdict.holder}.\n`);
  const { timeouts, daemon } = services.settings.current();
  return settleLock(await readRpc(services, "command-lock", { ...params, hold: true }, timeouts.lock_wait_ms + daemon.request_timeout_ms));
}

function shellPath(getenv: (name: string) => string | undefined): string {
  return getenv("SHELL") ?? (hostOs() === "windows" ? "bash" : "/bin/sh");
}

/** Run the command under the caller's shell, passing signals through; resolves its exit code. */
function runShell(command: string, held: readonly string[], getenv: (name: string) => string | undefined, environ: () => Readonly<Record<string, string | undefined>>): Promise<number> {
  const child = spawn(shellPath(getenv), ["-c", command], { stdio: "inherit", env: { ...environ(), [HELD_LOCKS_ENV]: held.join("\n") } });
  const forward = (signal: NodeJS.Signals) => { child.kill(signal); };
  const onSigint = () => { forward("SIGINT"); };
  const onSigterm = () => { forward("SIGTERM"); };
  return new Promise((resolve) => {
    // Every way the child ends comes through finish, which removes the signal listeners it added.
    const finish = (code: number) => {
      process.off("SIGINT", onSigint);
      process.off("SIGTERM", onSigterm);
      resolve(code);
    };
    process.on("SIGINT", onSigint);
    process.on("SIGTERM", onSigterm);
    child.on("error", (error) => { process.stdout.write(`orch lock: ${error.message}\n`); finish(EXIT_COMMAND_NOT_FOUND); });
    child.on("close", (code, signal) => { finish(code ?? (signal === null ? 1 : EXIT_SIGNAL_BASE)); });
  });
}

/** The spec parses only what precedes `--`; everything after it is the command, verbatim. */
export async function cmdLock(services: Services, args: string[]): Promise<void> {
  const separator = args.indexOf("--");
  const invocation = parseCommand("lock", separator === -1 ? args : args.slice(0, separator));
  const command = separator === -1 ? "" : args.slice(separator + 1).join(" ");
  if (invocation.positional.length || !command.trim()) throw usageError(invocation);
  const self = await whoAmI(services);
  const held = heldPatterns(services.machine.environ());
  const taken = await awaitLock(services, { command, cwd: process.cwd(), pid: process.pid, agent: self.id, held, waitingSince: services.machine.now() });
  try {
    process.exitCode = await runShell(command, [...held, ...taken], services.machine.getenv, services.machine.environ);
  } finally {
    // An unlock orchd never heard is stale once this process exits; the next taker replaces it.
    if (taken.length) await askDaemon(services, "command-unlock", { pid: process.pid }).catch(() => undefined);
  }
}
