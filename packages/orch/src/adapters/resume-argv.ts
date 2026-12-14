import type { SpawnOpts } from "../types/adapter.ts";

/** Add a harness's session selector to its interactive resume command. */
export function resumeArgv(
  interactiveArgv: (opts: SpawnOpts) => readonly string[],
  opts: SpawnOpts,
  selector: string,
  sessionId: string,
): readonly string[] {
  return [...interactiveArgv(opts), selector, sessionId];
}

/** A resume role for an adapter that appends its session selector to its interactive command. */
export function resumeBy(
  adapter: { interactiveArgv(opts: SpawnOpts): readonly string[] },
  selector: string,
): { readonly argv: (opts: SpawnOpts, sessionId: string) => readonly string[] } {
  return {
    argv: (opts, sessionId) => resumeArgv((options) => adapter.interactiveArgv(options), opts, selector, sessionId),
  };
}
