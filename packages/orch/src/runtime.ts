// The JS runtime orch runs under is a DECLARED value, never one inferred from PATH
// order. The vocabulary itself lives in the leaf `runtimes.ts` (imported here and
// re-exported, so there is exactly ONE definition); this module owns the
// invocation form for each runtime. The env allow list it hands deno comes from the
// leaf `shared/session-env.ts`, never from the adapter registry: importing the
// registry here put every harness shim on a module cycle back into runtime.ts.

import { SHIM_ENV_VARS } from "./shared/session-env.ts";
import type { OrchRuntime } from "./runtimes.ts";
import { binaryPath } from "./util.ts";

export { DEFAULT_RUNTIME, ORCH_RUNTIMES, type OrchRuntime } from "./runtimes.ts";
import type { ShimScope } from "./types/core.ts";
import type { Machine } from "./machine.ts";

/** The runtime THIS process runs under, from its own version table: a process cannot be wrong about its interpreter. */
export function runningRuntime(): OrchRuntime {
  const versions = process.versions;
  if (versions.bun) return "bun";
  if (versions.deno) return "deno";
  return "node";
}

/** The CLI and orchd spawn processes, dial the daemon and read the tree, so under deno they run with every permission. */
const DENO_FULL_ACCESS = ["run", "-A"];

/** What follows `#!/usr/bin/env` in an entrypoint that runs under `runtime`. */
export function shebangInterpreter(runtime: OrchRuntime): string {
  return runtime === "deno" ? ["-S", "deno", ...DENO_FULL_ACCESS].join(" ") : runtime;
}

/** The args that run an orch entrypoint under `runtime`, after the runtime's own binary. */
export function entrypointArgs(runtime: OrchRuntime, script: string, args: readonly string[]): string[] {
  return runtime === "deno" ? [...DENO_FULL_ACCESS, script, ...args] : [script, ...args];
}

/**
 * The argv that executes a plain ESM JS file under one runtime — the ONE
 * definition site, shared by every harness shim so the three can never drift.
 *
 * `bin` is an ABSOLUTE path when the runtime resolves on orch's PATH. The tool
 * that later spawns this command (a harness) may not share orch's PATH —
 * version managers (nvm, fnm, volta, asdf) and Windows-vs-WSL shells routinely
 * differ — so a bare name is a real portability hazard. The bare name is used
 * only as a fallback when resolution fails.
 *
 * Deno gets REAL permissions, derived from what the shims actually do, rather
 * than `--allow-all` (which would discard the only reason to run a shim under
 * deno at all). The shims send live status to orchd over its socket under $ORCH_DIR,
 * append to the presence history files there, read the transcript file a harness names
 * in its hook payload, and read the env vars above. They open NO network connections — hence no `--allow-net`, and no
 * `--allow-run` or `--allow-ffi`. `--allow-sys=homedir` is needed only because
 * presence falls back to `~/.orch` when ORCH_DIR is unset.
 *
 * Read scope deliberately does NOT enumerate every possible transcript location.
 * A path outside the allowed scope makes deno throw, and the shim's transcript
 * read is already wrapped in try/catch — it degrades to "no last-assistant text"
 * rather than failing. Allowing too little costs a detail; allowing too much costs the
 * sandbox.
 */
export function runtimeArgv(runtime: OrchRuntime, script: string, args: readonly string[], scope: ShimScope, getenv: Machine["getenv"]): string[] {
  const bin = binaryPath(runtime, getenv) ?? runtime;
  if (runtime !== "deno") return [bin, script, ...args];

  const readable = [scope.orchDir, script, ...(scope.readOnly ?? [])];
  return [
    bin,
    "run",
    `--allow-env=${SHIM_ENV_VARS.join(",")}`,
    "--allow-sys=homedir",
    `--allow-read=${readable.join(",")}`,
    `--allow-write=${scope.orchDir}`,
    script,
    ...args,
  ];
}
