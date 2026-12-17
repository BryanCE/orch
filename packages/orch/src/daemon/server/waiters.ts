/** Requests held open until something changes, by key. */
export interface Waiters {
  /** Resumes every waiter on `key`. */
  changed(key: string): void;
  /** Waits until `settled()` holds. `settled` is read at once, then after each change of any of
   *  `keys`. Resolves true when it holds, false when `waitMs` passes first. `waitMs` of undefined
   *  has no deadline: the wait ends only when `settled` holds. The wait joins its keys before each
   *  read, so a change during a read that takes time is not missed. */
  settledWithin(keys: readonly string[], waitMs: number | undefined, settled: () => boolean | Promise<boolean>): Promise<boolean>;
}

/** Waiters on their own keys. A waiter joins each of its keys and leaves all of them when it resumes. */
export function createWaiters(): Waiters {
  const waiting = new Map<string, Set<() => void>>();
  /** Join `keys` now. `woken` resolves at their next change, when `waitMs` passes, or on `leave`. */
  const join = (keys: readonly string[], waitMs: number | undefined): { readonly woken: Promise<void>; readonly leave: () => void } => {
    const joined = [...new Set(keys)];
    let timer: ReturnType<typeof setTimeout> | undefined;
    const { promise: woken, resolve } = Promise.withResolvers<void>();
    const wake = (): void => {
      if (timer !== undefined) clearTimeout(timer);
      for (const key of joined) {
        const set = waiting.get(key);
        if (set === undefined) continue;
        set.delete(wake);
        if (set.size === 0) waiting.delete(key);
      }
      resolve();
    };
    if (waitMs !== undefined) timer = setTimeout(wake, Math.max(0, waitMs));
    if (waitMs === undefined || waitMs > 0) {
      for (const key of joined) {
        const set = waiting.get(key) ?? new Set<() => void>();
        waiting.set(key, set);
        set.add(wake);
      }
    }
    return { woken, leave: wake };
  };
  return {
    changed(key) {
      for (const wake of [...(waiting.get(key) ?? [])]) wake();
    },
    async settledWithin(keys, waitMs, settled) {
      const deadline = waitMs === undefined ? undefined : performance.now() + waitMs;
      for (;;) {
        const remaining = deadline === undefined ? undefined : deadline - performance.now();
        const wait = join(keys, remaining);
        const holds = await settled();
        if (holds || (remaining !== undefined && remaining <= 0)) {
          wait.leave();
          return holds;
        }
        await wait.woken;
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

const OUTBOX_KEY = "outbox";
/** What the outbox loop waits on. Changed by `wakeOutbox`, never by a caller that is not in this module. */
export const outboxWaiters: Waiters = createWaiters();
let outboxWakes = 0;

/** Wakes the outbox loop: a write entered the outbox, a delivery attempt ended and set its retry
 *  time, or an agent's status or link changed. Every such write calls this and nothing else. */
export function wakeOutbox(): void {
  outboxWakes += 1;
  outboxWaiters.changed(OUTBOX_KEY);
}

/** How many times the outbox has been woken. The loop reads it before a drain and waits for a
 *  larger count after, so a wake during the drain is not lost. */
export function outboxWakeCount(): number {
  return outboxWakes;
}

/** Waits until the outbox is woken past `seen`, or until `waitMs` passes when it is set. */
export function outboxWaitSince(seen: number, waitMs: number | undefined): Promise<boolean> {
  return outboxWaiters.settledWithin([OUTBOX_KEY], waitMs, () => outboxWakes !== seen);
}

/** Called where an agent's status row is written or its link attaches or detaches: resumes the
 *  requests waiting on that agent, and wakes the outbox, which may now deliver to it. */
export function agentStatusChanged(key: string): void {
  statusWaiters.changed(key);
  wakeOutbox();
}
