import { call, printCalls } from "../calls.ts";
import { allBackends, getBackend, resolveBackend } from "../../../src/backends/registry.ts";

printCalls([
  call("allBackends", () => allBackends().map((backend) => backend.id)),
  ...["herdr", "headless", "tmux", "orca", "held", "unknown"].map((id) => call("getBackend", (value: string) => getBackend(value)?.id ?? null, id)),
  call("resolveBackend", (opts: { explicit?: string | null; configured?: string | null }) => resolveBackend(opts).id, { explicit: "tmux" }),
  call("resolveBackend", (opts: { explicit?: string | null; configured?: string | null }) => resolveBackend(opts).id, { configured: "orca" }),
  call("resolveBackend", (opts: { explicit?: string | null; configured?: string | null }) => resolveBackend(opts).id, { explicit: "herdr", configured: "orca" }),
  call("resolveBackend", (opts: { explicit?: string | null; configured?: string | null }) => resolveBackend(opts).id, { explicit: "nope" }),
  call("resolveBackend", (opts: { explicit?: string | null; configured?: string | null }) => resolveBackend(opts).id, { configured: "nope" }),
]);
