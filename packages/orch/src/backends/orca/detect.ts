import { createOrcaCli, type OrcaCli, type OrcaTerminal } from "./cli.ts";
import type { DetectedPlexer } from "../../types/backend.ts";
import type { PlexerEnv } from "../../shared/plexer-env.ts";
import { nonEmpty } from "../../text.ts";

export const ORCA_PANE_KEY = "ORCA_PANE_KEY";

export function callerOrcaPaneKey(env: PlexerEnv = process.env): string | undefined {
  return nonEmpty(env[ORCA_PANE_KEY]);
}

export async function currentOrcaTerminal(cli: OrcaCli, env: PlexerEnv = process.env): Promise<OrcaTerminal | undefined> {
  const key = callerOrcaPaneKey(env);
  return key === undefined ? undefined : (await cli.terminals()).find((row) => `${row.tabId}:${row.leafId}` === key);
}

export async function detectOrca(env: PlexerEnv): Promise<DetectedPlexer | undefined> {
  if (callerOrcaPaneKey(env) === undefined) return undefined;
  const cli = createOrcaCli();
  const [terminal, version] = await Promise.all([currentOrcaTerminal(cli, env), cli.version()]);
  return { plexer: "orca", handle: terminal?.handle, plexerVersion: version ?? undefined };
}
