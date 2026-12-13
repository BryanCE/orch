import { printCalls, type ParityCall } from "../../calls.ts";
import { checkRelease } from "../../../../src/daemon/server/update.ts";
import type { PackageManifest } from "../../../../src/util.ts";
interface UpdateSettings {
  check: boolean;
  channel: "stable" | "beta";
  registry_url: string;
  fetch_timeout_ms: number;
  install_command: readonly string[];
  install_timeout_ms: number;
}

const settings: UpdateSettings = {
  check: true,
  channel: "stable",
  registry_url: "https://registry.example/",
  fetch_timeout_ms: 1000,
  install_command: ["npm", "install", "-g"],
  install_timeout_ms: 1000,
};
const betaSettings: UpdateSettings = { ...settings, channel: "beta" };
const installed: PackageManifest = { name: "@example/orch", version: "1.0.0" };
const cases: { tags: Record<string, string>; settings: UpdateSettings }[] = [
  { tags: { latest: "1.2.0" }, settings },
  { tags: { latest: "1.0.0", beta: "1.1.0-beta.2" }, settings: betaSettings },
];
const calls: ParityCall[] = [];
for (const item of cases) {
  let result: unknown;
  try {
    result = await checkRelease(item.settings, installed, () => Promise.resolve({
      ok: true,
      status: 200,
      json: () => Promise.resolve({ "dist-tags": item.tags }),
    }));
  } catch (error: unknown) {
    result = { error: error instanceof Error ? error.message : String(error) };
  }
  calls.push({ fn: "CheckRelease", args: [item], result });
}
printCalls(calls);
