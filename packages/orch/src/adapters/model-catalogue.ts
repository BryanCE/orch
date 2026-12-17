import { execFileSync } from "node:child_process";
import { runCommand } from "../command.ts";
import { retryingAsync, retryingSync } from "../retry.ts";
import { clearCatalogues, readCatalogues, writeCatalogue } from "../store/catalogue-rows.ts";
import { binaryStamp, errorMessage } from "../util.ts";
import type { StoredCatalogue } from "../types/store.ts";
import type { ModelCatalogue } from "../types/adapter.ts";
import type { OrchDir, RetryPolicy } from "../types/core.ts";
import type { Logger } from "../types/core.ts";
import { BYTES_PER_KIB, KIB_PER_MIB, MS_PER_DAY } from "../units.ts";
import type { Machine } from "../machine.ts";

/** A cold registry on a slow machine takes far longer to print than a warm one, and giving up
 *  early strips every model out of setup rather than failing loudly. */
const CATALOGUE_TIMEOUT_MS = 60_000;

/** Some harnesses print hundreds of rows; node's 1 MB default truncates that into a throw. */
const CATALOGUE_MAX_BYTES = 32 * BYTES_PER_KIB * KIB_PER_MIB;

/** Re-reading a catalogue is free of side effects, so a slow or half-woken harness gets retried. */
const CATALOGUE_RETRY: RetryPolicy = { attempts: 2, delayMs: 500, backoff: 2 };

/** How long a stored answer stands before a read re-queries in the background. The stored answer
 *  is served either way — only a harness never asked before makes a caller wait. */
const CATALOGUE_REFRESH_MS = MS_PER_DAY;

/** A harness that could not answer is retried within the minute, not the day: the usual cause is
 *  a signed-out harness, and signing in must not take a day to take effect. */
const CATALOGUE_RETRY_MS = 60_000;

const CATALOGUE_EXEC = { encoding: "utf8", timeout: CATALOGUE_TIMEOUT_MS, maxBuffer: CATALOGUE_MAX_BYTES } as const;

/** One harness listing command and the binary that answers it. */
interface CatalogueQuery {
  readonly command: string;
  readonly binary: string | null;
  readonly bin: string;
  readonly argv: readonly string[];
  readonly stdin: string | undefined;
}

function catalogueQuery(bin: string, argv: readonly string[], stdin: string | undefined, getenv: Machine["getenv"]): CatalogueQuery {
  return { command: `${bin} ${argv.join(" ")}`, binary: binaryStamp(bin, getenv), bin, argv, stdin };
}

/** Run a listing command, closing its stdin after `stdin` so a request-answering harness exits. */
function queryAsync(query: CatalogueQuery): Promise<{ stdout: string }> {
  return runCommand(query.bin, query.argv, { timeout: CATALOGUE_TIMEOUT_MS, maxBuffer: CATALOGUE_MAX_BYTES, input: query.stdin });
}

/** Build one model catalogue for one composed process. Its in-memory answers and in-flight
 * queries are deliberately private to this instance. */
export function createModelCatalogue(orchDir: OrchDir, logger: Logger, now: () => number, getenv: Machine["getenv"]): ModelCatalogue {
  let stored: Map<string, StoredCatalogue> | undefined;
  const querying = new Map<string, Promise<void>>();

  /** Load the store only when this catalogue is first read or warmed. */
  function catalogues(): Map<string, StoredCatalogue> {
    stored ??= readCatalogues(orchDir);
    return stored;
  }

  function isStale(entry: StoredCatalogue): boolean {
    return now() - entry.at >= (entry.stdout ? CATALOGUE_REFRESH_MS : CATALOGUE_RETRY_MS);
  }

  function record(command: string, binary: string | null, stdout: string): void {
    const entry = { binary, at: now(), stdout };
    catalogues().set(command, entry);
    writeCatalogue(orchDir, command, entry);
  }

  /** An unanswerable harness lists nothing rather than failing the caller; the reason goes to stdout. */
  function recordFailure(query: CatalogueQuery, error: unknown): void {
    logger.warn("models.catalogue-failed", { command: query.command, bin: query.bin, error: errorMessage(error) });
    process.stdout.write(`  warning: ${query.command} failed; ${query.bin} lists no models (${errorMessage(error)})\n`);
    record(query.command, query.binary, "");
  }

  /** Re-stamp what the last successful query returned, so a failed refresh costs one cycle
   * rather than making every read re-query. The old binary stamp stays, so a new binary still
   * counts as unasked. */
  function keepLastAnswer(query: CatalogueQuery): void {
    const last = catalogues().get(query.command);
    record(query.command, last ? last.binary : query.binary, last?.stdout ?? "");
  }

  /** Ask the harness off the main path; concurrent callers join the one query. Failure is silent:
   *  nobody asked for this answer yet, and the last good one still stands. */
  function queryInBackground(query: CatalogueQuery): Promise<void> {
    const running = querying.get(query.command);
    if (running) return running;
    const pending = retryingAsync(query.command, () => queryAsync(query), CATALOGUE_RETRY)
      .then(({ stdout }) => { record(query.command, query.binary, stdout); })
      .catch(() => { keepLastAnswer(query); })
      .finally(() => { querying.delete(query.command); });
    querying.set(query.command, pending);
    return pending;
  }

  /** The stored answer from this same binary, refreshed in the background once stale. An answer
   *  from another binary is no answer: an updated harness can list models the old one did not. */
  function readCachedCatalogue(query: CatalogueQuery): StoredCatalogue | undefined {
    const answer = catalogues().get(query.command);
    if (answer?.binary !== query.binary) return undefined;
    if (isStale(answer)) void queryInBackground(query);
    return answer;
  }

  /** Run a harness's model-listing command. A stored answer is served at once and re-queried in
   * the background once stale, so only a harness never asked before makes the caller wait.
   * Empty string when it cannot answer, reason on stdout. */
  function read(bin: string, argv: readonly string[], stdin?: string): string {
    const query = catalogueQuery(bin, argv, stdin, getenv);
    const answer = readCachedCatalogue(query);
    if (answer) return answer.stdout;
    try {
      const stdout = retryingSync(query.command, () => execFileSync(bin, [...argv], { ...CATALOGUE_EXEC, input: stdin, stdio: ["pipe", "pipe", "ignore"] }), CATALOGUE_RETRY);
      record(query.command, query.binary, stdout);
      return stdout;
    } catch (error: unknown) {
      recordFailure(query, error);
      return "";
    }
  }

  /** Read a harness's catalogue into the store without making the caller wait, so the answer is
   * already there when something asks. Speculative, so a harness whose binary is absent is
   * skipped silently — orch warms every harness it knows of, selected or not. */
  function warm(bin: string, argv: readonly string[], stdin?: string): Promise<void> {
    const query = catalogueQuery(bin, argv, stdin, getenv);
    if (query.binary === null) return Promise.resolve();
    if (readCachedCatalogue(query)) return Promise.resolve();
    return queryInBackground(query);
  }

  /** Forget every answer, in memory and on disk, so the next read asks the harnesses again. For
   * the operator who just installed a model and will not wait out the refresh cycle. */
  function forget(): void {
    stored = new Map();
    clearCatalogues(orchDir);
  }

  return { read, warm, forget };
}
