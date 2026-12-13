import { call, printCalls } from "../../calls.ts";
import { planShimInstall } from "../../../../src/daemon/server/setup.ts";
import { resolveAdapter } from "../../../../src/adapters/registry.ts";
import type { AdapterId } from "../../../../src/types/adapter.ts";

/** The plan for an adapter, with or without its shim role. An invocation is recorded by its outcome alone, since its role is an object of functions. */
function plan(id: AdapterId, hasShim: boolean): unknown {
  const adapter = resolveAdapter(id);
  const result = planShimInstall(hasShim ? adapter : { ...adapter, shim: null });
  return result.outcome === "invoke" ? { outcome: "invoke" } : result;
}

printCalls([
  call("PlanShimInstall", plan, "claude", true),
  call("PlanShimInstall", plan, "claude", false),
  call("PlanShimInstall", plan, "pi", false),
]);
