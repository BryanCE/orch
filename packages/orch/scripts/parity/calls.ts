/** The parity kit's recorder. A parity script calls TypeScript functions over cases, records each
 *  call with `call`, and prints them with `printCalls`; the Go test in packages/orch-go/internal/parity
 *  reads that output and compares each Go port with the recorded result. */

/** One recorded call: the function's name, its arguments and what it returned. */
export interface ParityCall {
  fn: string;
  args: unknown[];
  result: unknown;
}

/** Runs `run(...args)` and records it. When `run` throws, the result is `{ error: <the message> }`. */
export function call<A extends unknown[], R>(fn: string, run: (...args: A) => R, ...args: A): ParityCall {
  try {
    return { fn, args, result: run(...args) };
  } catch (error) {
    return { fn, args, result: { error: error instanceof Error ? error.message : String(error) } };
  }
}

/** `call` for a function that returns a promise: the settled value is recorded, and a rejection as `{ error }`. */
export async function callAsync<A extends unknown[], R>(fn: string, run: (...args: A) => Promise<R>, ...args: A): Promise<ParityCall> {
  try {
    return { fn, args, result: await run(...args) };
  } catch (error) {
    return { fn, args, result: { error: error instanceof Error ? error.message : String(error) } };
  }
}

/** Writes the calls to stdout as JSON, after mapping each argument and result through `plain`. */
export function printCalls(calls: ParityCall[]): void {
  const plained = calls.map((recorded) => ({ fn: recorded.fn, args: plain(recorded.args), result: plain(recorded.result) }));
  process.stdout.write(`${JSON.stringify({ calls: plained }, null, 2)}\n`);
}

/** Converts a value to what JSON can hold, at every depth: a Map becomes an object, a Set a sorted
 *  array (sorted by its JSON text), undefined object values are omitted and undefined array values become null. */
function plain(value: unknown): unknown {
  if (value instanceof Map) {
    const out: Record<string, unknown> = {};
    for (const [key, item] of value) {
      if (item !== undefined) out[String(key)] = plain(item);
    }
    return out;
  }
  if (value instanceof Set) {
    return plainItems([...value]).sort((a, b) => {
      const x = JSON.stringify(a);
      const y = JSON.stringify(b);
      return x < y ? -1 : x > y ? 1 : 0;
    });
  }
  if (Array.isArray(value)) return plainItems(value);
  if (typeof value === "object" && value !== null) {
    const out: Record<string, unknown> = {};
    for (const [key, item] of Object.entries(value)) {
      if (item !== undefined) out[key] = plain(item);
    }
    return out;
  }
  return value;
}

/** Maps each item through `plain`, preserving undefined array positions as null. */
function plainItems(items: unknown[]): unknown[] {
  return items.map((item) => item === undefined ? null : plain(item));
}
