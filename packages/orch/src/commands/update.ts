// `orch update`: what orch's release channel points at, and installing it. orchd checks, installs
// and restarts itself; this command asks, confirms what ends, and runs doctor's fixes after, as a
// fresh install does.
import { usageError } from "../cli/usage.ts";
import { EXIT_CODES } from "../protocol/cli.ts";
import { projectRoot } from "../util.ts";
import { confirmEndsHeld, fetchDaemonStatus, readRpc, waitForDaemon, writeRpc } from "./daemon.ts";
import { askDoctor } from "./doctor.ts";
import { timeoutMs } from "./machine.ts";
import { parseCommand } from "./registry.ts";
import type { Services } from "../types/services.ts";

function writeLine(text: string): void {
  process.stdout.write(`${text}\n`);
}

export async function cmdUpdate(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("update", args);
  const { flags, positional } = invocation;
  if (positional.length > 0) throw usageError(invocation);
  const update = services.settings.effective().update;
  const release = await readRpc(services, "update-check", undefined, update.fetch_timeout_ms + timeoutMs(services, "machine_ms"));
  if (!release.newer) {
    writeLine(`orch ${release.installed} is the newest ${release.channel} release.`);
    return;
  }
  writeLine(`orch ${release.latest} is out on the ${release.channel} channel; you have ${release.installed}.`);
  if (flags.has("--check")) {
    writeLine("Run orch update to install it.");
    return;
  }
  const before = await fetchDaemonStatus(services.orchDir, services.settings.current().daemon.request_timeout_ms, services.machine.getenv);
  confirmEndsHeld("update", before.held, flags.has("--yes"));
  writeLine(`Installing ${release.name}@${release.latest}. orchd restarts on it when it is in.`);
  const done = await writeRpc(services, "update", { version: release.latest }, {}, update.fetch_timeout_ms + update.install_timeout_ms);
  if (!done.updated) {
    writeLine(`orch ${done.installed} is already the newest ${release.channel} release.`);
    return;
  }
  const after = await waitForDaemon(services.orchDir, before.startedAt);
  writeLine(`orch ${done.installed} is installed; orchd restarted on it (pid ${after.pid}).`);
  const doctor = await askDoctor(services, { fix: true, project: projectRoot(services.machine.getenv) });
  for (const change of doctor.changes) writeLine(`  ${change}`);
  const failed = doctor.results.filter((result) => result.status === "fail");
  if (failed.length > 0) {
    writeLine(`orch doctor still finds ${failed.length} problem${failed.length === 1 ? "" : "s"} after the update; run orch doctor to see them.`);
    process.exitCode = EXIT_CODES.failure.code;
  }
}
