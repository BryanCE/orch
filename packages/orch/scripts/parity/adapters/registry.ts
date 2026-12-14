import { call, printCalls } from "../calls.ts";
import { allAdapters, getAdapter, resolveAdapter } from "../../../src/adapters/registry.ts";

printCalls([
  call("allAdapters", () => allAdapters().map((adapter) => adapter.id)),
  ...["pi", "omp", "codex", "claude", "opencode", "unknown", ""].flatMap((id) => [
    call("getAdapter", (value: string) => getAdapter(value)?.id ?? null, id),
    call("resolveAdapter", (value: string) => resolveAdapter(value).id, id),
  ]),
]);
