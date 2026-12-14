/** Requests held open until something changes, by key. */
export interface Waiters {
  /** Resumes every waiter on `key`. */
  changed(key: string): void;
  /** Waits until `settled()` holds. `settled` is read at once, then after each change of any of
   *  `keys`. Resolves true when it holds, false when `waitMs` passes first. Nothing runs between a
   *  read and the wait that follows it, so no change is missed. */
  settledWithin(keys: readonly string[], waitMs: number, settled: () => boolean): Promise<boolean>;
}

/** Waiters on their own keys. A waiter joins each of its keys and leaves all of them when it resumes. */
export function createWaiters(): Waiters {
  const waiting = new Map<string, Set<() => void>>();
  const next = (keys: readonly string[], waitMs: number): Promise<void> =>
    new Promise((resolve) => {
      const joined = [...new Set(keys)];
      const wake = (): void => {
        clearTimeout(timer);
        for (const key of joined) {
          const set = waiting.get(key);
          if (set === undefined) continue;
          set.delete(wake);
          if (set.size === 0) waiting.delete(key);
        }
        resolve();
      };
      const timer = setTimeout(wake, Math.max(0, waitMs));
      if (waitMs <= 0) return;
      for (const key of joined) {
        const set = waiting.get(key) ?? new Set<() => void>();
        waiting.set(key, set);
        set.add(wake);
      }
    });
  return {
    changed(key) {
      for (const wake of [...(waiting.get(key) ?? [])]) wake();
    },
    async settledWithin(keys, waitMs, settled) {
      const deadline = Date.now() + waitMs;
      for (;;) {
        if (settled()) return true;
        const remaining = deadline - Date.now();
        if (remaining <= 0) return false;
        await next(keys, remaining);
      }
    },
  };
}

/** What orchd's requests wait on. Keyed by agent id: changed when a question of the agent is asked,
 *  answered or dropped. */
export const questionWaiters: Waiters = createWaiters();
/** What orchd's requests wait on. Keyed by agent id: changed when the agent's status row is written
 *  or its bridge attaches or detaches. */
export const statusWaiters: Waiters = createWaiters();
/** What orchd's requests wait on. Keyed by agent id: changed when the agent's row is created. */
export const agentWaiters: Waiters = createWaiters();
/** What orchd's requests wait on. Keyed by lock pattern: changed when a command lock on the pattern
 *  is released. */
export const lockWaiters: Waiters = createWaiters();
