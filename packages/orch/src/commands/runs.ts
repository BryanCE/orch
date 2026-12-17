import { renderTable } from "../table.ts";
import { collapse } from "../util.ts";
import { truncate } from "../text.ts";
import { formatTimestamp } from "../format.ts";
import { parseCommand } from "./registry.ts";
import { readRpc } from "./daemon.ts";
import { callerCredential } from "../identity/credential.ts";
import { usageError } from "../cli/usage.ts";
import { readCount } from "../cli/count.ts";
import type { RunRecord } from "../protocol/shapes/fleet.ts";
import { RUNS_OUTPUT } from "../protocol/output/daemon.ts";
import type { z } from "zod";
import type { Services } from "../types/services.ts";
import { MS_PER_SECOND, SECONDS_PER_MINUTE } from "../units.ts";

/** A running row has no duration yet; never turn that into a misleading zero. */
function formatRunDuration(run: Pick<RunRecord, "startedAt" | "finishedAt">): string {
  if (run.finishedAt === undefined) return "running";
  const started = run.startedAt;
  const finished = run.finishedAt;
  if (!Number.isFinite(started) || !Number.isFinite(finished)) return "?";
  const seconds = Math.max(0, (finished - started) / MS_PER_SECOND);
  if (seconds < SECONDS_PER_MINUTE) return `${seconds < 10 ? seconds.toFixed(1) : Math.round(seconds)}s`;
  const minutes = Math.floor(seconds / SECONDS_PER_MINUTE);
  const remainder = Math.round(seconds % SECONDS_PER_MINUTE);
  return `${minutes}m ${String(remainder).padStart(2, "0")}s`;
}

/** A cost in dollars, or a dash when the harness reported none. */
export function formatCost(cost: number | undefined): string {
  return cost === undefined ? "-" : `$${cost.toFixed(2)}`;
}

function formatTokens(run: RunRecord): string {
  if (run.tokensIn === undefined && run.tokensOut === undefined) return "-";
  return `${run.tokensIn ?? 0}/${run.tokensOut ?? 0}`;
}

/** Convert stored rows into the glanceable table used by `orch runs`. */
export function renderRuns(runs: readonly RunRecord[]): string {
  if (!runs.length) return "No runs.";
  const rows = runs.map((run) => [
    formatTimestamp(run.startedAt),
    formatRunDuration(run),
    run.agentKey,
    run.model ?? "-",
    run.state,
    formatCost(run.cost),
    formatTokens(run),
    truncate(collapse(run.task ?? ""), 60),
  ]);
  return renderTable(["STARTED", "DURATION", "AGENT", "MODEL", "STATE", "COST", "TOKENS", "TASK"], rows, [19, 10, 30, 28, 12, 10, 14, 60]);
}

/** List durable dispatch history, optionally narrowed to one resolved agent. */
export async function cmdRuns(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("runs", args);
  const { flags, positional } = invocation;
  if (positional.length > 1) throw usageError(invocation);
  const target = positional[0];
  const limit = readCount(invocation);
  const json = flags.has("--json");
  const { runs } = await readRpc(services, "runs", { caller: callerCredential(services.machine.getenv), ...(target === undefined ? {} : { target }), ...(limit === undefined ? {} : { limit }) });
  if (json) {
    const output = runs satisfies z.infer<typeof RUNS_OUTPUT>;
    process.stdout.write(JSON.stringify(output, null, 2) + "\n");
    return;
  }
  process.stdout.write(renderRuns(runs) + "\n");
}

