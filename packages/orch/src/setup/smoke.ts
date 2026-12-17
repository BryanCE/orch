import { errorMessage } from "../util.ts";
import { nonEmpty } from "../text.ts";
import { cmdSpawn } from "../commands/spawn/index.ts";
import { registerCaller } from "../commands/self.ts";
import { askDaemon, callDaemon } from "../commands/daemon.ts";
import { readFleet } from "../commands/fleet.ts";
import { hostCallTimeoutMs } from "../commands/host.ts";
import { callerCredential } from "../identity/credential.ts";

import { MS_PER_SECOND } from "../units.ts";
import type { SmokeSteps } from "../types/command.ts";
import type { Services } from "../types/services.ts";

/** Spawn one headless agent through the real `orch spawn` path and return the newly-recorded key. */
async function spawnHeadlessSmokeAgent(services: Services, cwd: string, prompt: string): Promise<string> {
  await registerCaller(services);
  const before = new Set((await readFleet(services, true)).views.map((view) => view.id));
  await cmdSpawn(services, ["orch-smoke", "--form", "oneshot", "--dir", cwd, "--prompt", prompt]);
  const after = (await readFleet(services, true)).views;
  // The row that was not there before the single-agent spawn IS the smoke agent. The spawn names the
  // form it needs, one that runs with no terminal, and orchd places it on a backend that runs that
  // form: nothing here names or re-checks a backend.
  const key = after.find((view) => !before.has(view.id))?.id;
  if (!key) throw new Error("headless spawn recorded no new agent");
  return key;
}

/** The trivial task the smoke agent is launched on. `orch spawn` adds the worker header. */
function buildSmokePrompt(): string {
  return "Reply with the single word: ready";
}

/** The result the agent reported, read through orchd; undefined until it reports one. */
async function readSmokeResult(services: Services, key: string): Promise<string | undefined> {
  const { reading } = await askDaemon(services, "agent-read", { caller: callerCredential(services.machine.getenv), key, read: { kind: "result" } });
  if (reading.kind !== "result" || reading.lookup.kind !== "found" || reading.lookup.source !== "presence") return undefined;
  const payload = reading.lookup.payload;
  return typeof payload === "string" ? nonEmpty(payload) : JSON.stringify(payload);
}

/** Holds through orchd until the agent's result is stored or `waitMs` passes; true when it is stored. */
async function awaitSmokeResult(services: Services, key: string, waitMs: number): Promise<boolean> {
  const { reached } = await askDaemon(services, "agent-wait", { caller: callerCredential(services.machine.getenv), target: key, until: { kind: "result" }, timeoutMs: waitMs }, waitMs + hostCallTimeoutMs(services));
  return reached;
}

/** Best-effort close of the headless smoke agent, through orchd. */
async function closeSmokeAgent(services: Services, key: string): Promise<void> {
  try {
    await callDaemon(services, "agent-closed", { key });
  } catch {
    // A leaked headless process is reaped by `orch clean`; never let teardown mask the verdict.
  }
}

function defaultSmokeSteps(services: Services): SmokeSteps {
  return {
    spawnHeadless: (cwd, prompt) => spawnHeadlessSmokeAgent(services, cwd, prompt),
    buildPrompt: buildSmokePrompt,
    awaitResult: (key, waitMs) => awaitSmokeResult(services, key, waitMs),
    readResultText: (key) => readSmokeResult(services, key),
    cleanup: (key) => closeSmokeAgent(services, key),
    now: () => services.machine.now(),
    timeoutMs: services.settings.current().timeouts.setup_smoke_ms,
  };
}

/** The closing smoke round-trip (12.5): spawn a headless agent ON a trivial prompt through orchd
 * and read its result back — so "setup completed" means orch can actually deliver work. The work
 * goes in at spawn because a detached agent has no TTY to idle on: it runs its prompt and exits.
 * Reports the verdict and returns it; setup's exit code is never touched. Every step is injectable
 * so the failure paths are testable without a live agent. */
export async function runSetupSmoke(services: Services, cwd: string, steps: Partial<SmokeSteps> = {}): Promise<boolean> {
  const step = { ...defaultSmokeSteps(services), ...steps };
  let key: string;
  try {
    key = await step.spawnHeadless(cwd, step.buildPrompt());
  } catch (error: unknown) {
    services.logger.error("setup.smoke-spawn-failed", { error: errorMessage(error) });
    process.stdout.write(
      `Smoke failed: orch could not deliver work - the headless spawn was rejected (${errorMessage(error)}).\n` +
      `  "setup completed" does not yet mean orch can deliver work; check 'orch daemon status'.\n`,
    );
    return false;
  }
  const deadline = step.now() + step.timeoutMs;
  const waitMs = deadline - step.now();
  const stored = waitMs > 0 && await step.awaitResult(key, waitMs);
  const result = stored ? await step.readResultText(key) : undefined;
  await step.cleanup(key);
  if (!result) {
    services.logger.error("setup.smoke-timeout", { key, timeoutMs: step.timeoutMs });
    process.stdout.write(
      `Smoke failed: the agent launched but no result came back within ${Math.round(step.timeoutMs / MS_PER_SECOND)}s - orch did not complete a work round-trip.\n` +
      `  Check the harness auth and 'orch tail ${key}'.\n`,
    );
    return false;
  }
  process.stdout.write("Smoke ok - orch spawned a headless agent on a prompt and read its result back. orch can deliver work.\n");
  return true;
}
