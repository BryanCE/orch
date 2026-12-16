import { hostname } from "node:os";

/** What one process reads from the machine it runs on. A root (bin/orch.ts, orchd's entry) builds it
 *  once with `machineFromProcess`, and everything below receives the part it reads. */
export interface Machine {
  readonly getenv: (name: string) => string | undefined;
  readonly environ: () => Readonly<Record<string, string | undefined>>;
  readonly now: () => number;
  readonly hostname: () => string;
}

/** The facts of the real machine. Only a root calls it. */
export function machineFromProcess(): Machine {
  return {
    getenv: (name) => process.env[name],
    environ: () => ({ ...process.env }),
    now: Date.now,
    hostname,
  };
}
