import { errorMessage, sleep, sleepSync } from "./util.ts";
import type { RetryPolicy } from "./types/core.ts";

const DEFAULT_RETRY: RetryPolicy = { attempts: 3, delayMs: 250, backoff: 3 };

export interface RetryOptions<T> {
  readonly sleepAsync?: (ms: number) => Promise<void>;
  readonly sleepSync?: (ms: number) => void;
  readonly retryOnResult?: (value: T) => boolean;
}

function waitMs(policy: RetryPolicy, attempt: number): number {
  return policy.delayMs * policy.backoff ** attempt;
}

/** The wait before the attempt after a failed one, or null when the policy has none left. Throws error when the policy does not retry it. */
function waitAfterFailure(policy: RetryPolicy, attempt: number, error: unknown): number | null {
  if (policy.retryable !== undefined && !policy.retryable(error)) throw error;
  return attempt < policy.attempts - 1 ? waitMs(policy, attempt) : null;
}

function exhausted(label: string, policy: RetryPolicy, last: unknown): Error {
  return new Error(`${label} failed after ${policy.attempts} attempts: ${errorMessage(last)}`);
}

/** Reattempt an asynchronous operation until it succeeds or the policy runs out, then throw. */
export async function retryingAsync<T>(
  label: string,
  operation: () => T | Promise<T>,
  policy: RetryPolicy = DEFAULT_RETRY,
  options: RetryOptions<T> = {},
): Promise<T> {
  let last: unknown;
  for (let attempt = 0; attempt < policy.attempts; attempt++) {
    try {
      const value = await operation();
      if (options.retryOnResult?.(value) !== true || attempt >= policy.attempts - 1) return value;
      const delay = waitMs(policy, attempt);
      await (options.sleepAsync?.(delay) ?? sleep(delay));
    } catch (error: unknown) {
      last = error;
      const delay = waitAfterFailure(policy, attempt, error);
      if (delay !== null) await (options.sleepAsync?.(delay) ?? sleep(delay));
    }
  }
  throw exhausted(label, policy, last);
}

/** Reattempt a synchronous operation until it succeeds or the policy runs out, then throw. */
export function retryingSync<T>(
  label: string,
  operation: () => T,
  policy: RetryPolicy = DEFAULT_RETRY,
  options: RetryOptions<T> = {},
): T {
  let last: unknown;
  for (let attempt = 0; attempt < policy.attempts; attempt++) {
    try {
      const value = operation();
      if (options.retryOnResult?.(value) !== true || attempt >= policy.attempts - 1) return value;
      (options.sleepSync ?? sleepSync)(waitMs(policy, attempt));
    } catch (error: unknown) {
      last = error;
      const delay = waitAfterFailure(policy, attempt, error);
      if (delay !== null) (options.sleepSync ?? sleepSync)(delay);
    }
  }
  throw exhausted(label, policy, last);
}
