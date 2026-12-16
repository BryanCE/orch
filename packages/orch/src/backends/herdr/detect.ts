import type { DetectedPlexer } from "../../types/backend.ts";
import type { PlexerEnv } from "../../shared/plexer-env.ts";
import { createHerdrCli } from "./cli.ts";

/** The variable herdr sets in a pane to that pane's id. */
export const HERDR_PANE_ENV = "HERDR_PANE_ID";

export function herdrEnvironmentPresent(env: PlexerEnv = process.env): boolean {
  return env.HERDR_ENV === "1";
}

export function callerPaneHandle(env: PlexerEnv = process.env): string | undefined {
  return env[HERDR_PANE_ENV];
}

export function insideHerdr(env: PlexerEnv = process.env): boolean {
  return herdrEnvironmentPresent(env) || callerPaneHandle(env) !== undefined;
}

export async function detectHerdr(env: PlexerEnv): Promise<DetectedPlexer | undefined> {
  return insideHerdr(env)
    ? { plexer: "herdr", handle: callerPaneHandle(env), plexerVersion: (await createHerdrCli().version()) ?? undefined }
    : undefined;
}
