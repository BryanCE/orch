/** Open requests waiting for a question of one agent to change. */
const waiters = new Map<string, Set<() => void>>();

export function questionsChanged(agentId: string): void {
  for (const wake of [...(waiters.get(agentId) ?? [])]) wake();
}

/** Wait for a write or the deadline, removing both the timer and the registration on either path. */
export function nextQuestionChange(agentId: string, waitMs: number): Promise<void> {
  return new Promise((resolve) => {
    const waiting = waiters.get(agentId) ?? new Set<() => void>();
    waiters.set(agentId, waiting);
    const wake = (): void => {
      clearTimeout(timer);
      waiting.delete(wake);
      if (waiting.size === 0) waiters.delete(agentId);
      resolve();
    };
    const timer = setTimeout(wake, waitMs);
    waiting.add(wake);
  });
}
