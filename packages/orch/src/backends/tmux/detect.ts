import type { DetectedPlexer } from "../../types/backend.ts";
import type { PlexerEnv } from "../../shared/plexer-env.ts";

/** The variable tmux sets in a pane to that pane's id. */
export const CALLER_PANE_ENV = "TMUX_PANE";

export function insideTmux(env: PlexerEnv = process.env): boolean {
  return !!env.TMUX;
}

export function callerTmuxPane(env: PlexerEnv = process.env): string | undefined {
  return env[CALLER_PANE_ENV];
}

export function detectTmux(env: PlexerEnv): Promise<DetectedPlexer | undefined> {
  return Promise.resolve(insideTmux(env) ? { plexer: "tmux", handle: callerTmuxPane(env) } : undefined);
}
