import type { OrchDir } from "../../types/core.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { homeDir } from "../../shared/home.ts";
import { hostOs } from "../../host.ts";
import type { DaemonDiscoveryFiles, DaemonRuntimeFiles } from "../../types/daemon.ts";
import { DAEMON_FILES, DAEMON_PORT } from "../../protocol/discovery.ts";
import { nonEmpty } from "../../text.ts";

/** Machine-wide discovery is deliberately independent of `$ORCH_DIR`. Tests and
 *  installations may override the native runtime root, but clients never derive
 *  an address from their private store. */
export function daemonDiscoveryFiles(getenv: (name: string) => string | undefined): DaemonDiscoveryFiles {
  const root = nonEmpty(getenv("ORCH_DAEMON_DISCOVERY_DIR"))
    ?? nonEmpty(getenv("XDG_RUNTIME_DIR"))
    ?? (hostOs() === "windows" ? nonEmpty(getenv("LOCALAPPDATA")) : undefined)
    ?? join(tmpdir(), `orchd-${homeDir(getenv).replace(/[^a-zA-Z0-9_.-]/g, "_")}`);
  return { registration: join(root, DAEMON_FILES.registration) };
}

export function daemonRuntimeFiles(orchDir: OrchDir): DaemonRuntimeFiles {
  return {
    lock: join(orchDir, DAEMON_FILES.lock),
    socket: join(orchDir, DAEMON_FILES.socket),
    port: join(orchDir, DAEMON_FILES.port),
    token: join(orchDir, DAEMON_FILES.token),
  };
}

/** The files a departed orchd must not leave behind. The log survives: it is the
 *  record of why the last daemon died. */
export function daemonOwnershipFiles(orchDir: OrchDir): readonly string[] {
  const files = daemonRuntimeFiles(orchDir);
  return [files.lock, files.socket, files.port, files.token];
}

/**
 * The TCP port orchd advertised in `orchd.port`, or undefined when the file is
 * absent, unparseable, or holds an out-of-range port.
 */
export function readPortPath(file: string): number | undefined {
  let text: string;
  try {
    text = readFileSync(file, "utf8").trim();
  } catch {
    return undefined;
  }
  try {
    const parsed = DAEMON_PORT.safeParse(Number(text.trim()));
    return parsed.success ? parsed.data : undefined;
  } catch {
    return undefined;
  }
}
