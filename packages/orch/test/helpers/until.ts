/** How long a test waits for a condition before it names what never happened. It stays under
 *  the runner's per-test timeout, so a stuck wait fails with its own message. */
const WAIT_BUDGET_MS = 10_000;

/** How often a waiting test checks its condition again. */
const POLL_MS = 5;

/** Wait until `ready()` holds. Throw "timed out waiting for <what>" when it never does. */
export async function until(what: string, ready: () => boolean): Promise<void> {
  const deadline = Date.now() + WAIT_BUDGET_MS;
  while (!ready()) {
    if (Date.now() >= deadline) throw new Error(`timed out waiting for ${what}`);
    await new Promise((resolve) => setTimeout(resolve, POLL_MS));
  }
}
