import { call, printCalls } from "../../calls.ts";
import { requireReadOnlyAble } from "../../../../src/daemon/server/launch-policy.ts";
import { allAdapters } from "../../../../src/adapters/registry.ts";

const adapters = allAdapters();
const able = adapters.find((adapter) => adapter.readOnly !== null);
const unable = adapters.find((adapter) => adapter.readOnly === null);
if (able === undefined || unable === undefined) throw new Error("adapter registry must include read-only-capable and incapable harnesses");

function check(id: string, name: string, readOnly: { readonly out: string | null } | null): string {
  const adapter = adapters.find((candidate) => candidate.id === id);
  if (adapter === undefined) throw new Error(`unknown adapter ${id}`);
  requireReadOnlyAble(adapter, name, readOnly, (message) => new Error(message));
  return "ok";
}

printCalls([
  call("requireReadOnlyAble", check, unable.id, "worker", null),
  call("requireReadOnlyAble", check, able.id, "worker", { out: null }),
  call("requireReadOnlyAble", check, unable.id, "worker", { out: "/tmp/output" }),
]);
