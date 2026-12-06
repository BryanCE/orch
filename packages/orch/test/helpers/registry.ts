// Stand-ins for the npm registry, so no test reaches the network.
import type { Fetcher } from "../../src/daemon/server/update.ts";

/** A registry that cannot be reached. */
export const offline: Fetcher = () => Promise.reject(new Error("offline in tests"));

/** A registry whose package carries these dist-tags; it records each URL asked. */
export function registryWith(distTags: Record<string, string>, asked: string[] = []): Fetcher {
  return (url) => {
    asked.push(url);
    return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ name: "@bryance/orch", "dist-tags": distTags }) });
  };
}
