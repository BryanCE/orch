import type { OrchDir } from "../../../types/core.ts";
import { computeCodeHash } from "../../../daemon/client/process.ts";
import { EXTENSION_NAMES, extensionBundlePath } from "../../../bridge-bundles/metadata.ts";
import { loadPresence, presenceRootFault } from "../../../presence/store.ts";
import { packageRoot, reinstallCommand } from "../../../util.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

/**
 * Hashes of the bridge bundles currently on disk — one per harness, since each
 * ships its own composition root. A pane is judged against the whole set: an
 * agent whose hash matches its own harness's bundle is current, and comparing it against another's
 * would report a fleet-wide failure that is really just "a different harness".
 */
function shippedBundleHashes(bundlePath?: string): ReadonlySet<string> {
  const bundles = bundlePath ? [bundlePath] : EXTENSION_NAMES.map((name) => extensionBundlePath(packageRoot(), name));
  return new Set(bundles.flatMap((bundle) => {
    try { return [computeCodeHash(bundle)]; } catch { return []; }
  }));
}

/** Verify each harness's orch hooks are installed and target this checkout's shim. */
export async function checkExtensionStaleness(here: Here, orchDir: OrchDir, bundlePath?: string): Promise<CheckResult> {
  await Promise.resolve();
  const id = "extension-staleness";
  const label = "Extension staleness";
  const fault = presenceRootFault(orchDir);
  if (fault) return { id, label, status: "fail", detail: `${fault}; remove it so orch can create the agents directory` };
  const entries = loadPresence(here, orchDir);
  if (!entries.size) return { id, label, status: "ok", detail: "no live agents with extension hashes" };

  const diskHashes = shippedBundleHashes(bundlePath);
  if (!diskHashes.size) return { id, label, status: "warn", detail: `extension bundles are missing from the install; fix: ${reinstallCommand()}` };
  const stale: string[] = [];
  let liveWithHash = 0;
  for (const entry of entries.values()) {
    const extensionHash = entry.status?.extensionHash;
    if (entry.liveness !== "alive" || typeof extensionHash !== "string") continue;
    liveWithHash += 1;
    if (!diskHashes.has(extensionHash)) stale.push(entry.key);
  }

  if (stale.length) {
    return {
      id,
      label,
      status: "warn",
      detail: `stale extension panes: ${stale.join(", ")}; hint: ${stale.map((name) => `orch reload ${name}`).join("; ")}`,
    };
  }
  if (!liveWithHash) return { id, label, status: "ok", detail: "no live agents with extension hashes" };
  return { id, label, status: "ok", detail: `all live extension hashes match a shipped bundle (${[...diskHashes].join(", ")})` };
}
