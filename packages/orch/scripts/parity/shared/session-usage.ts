import { isSessionUsage, sessionUsageCost } from "../../../src/shared/session-usage.ts";
import { call, printCalls } from "../calls.ts";
printCalls([
 ...[{}, { input: 1, output: 2 }, { cacheRead: "x" }, { cost: 1.25 }, { cost: { total: 2 } }, { cost: { total: "x" } }, []].map(value => call("isSessionUsage", isSessionUsage, value)),
 call("sessionUsageCost", sessionUsageCost, { cost: 1.25 }), call("sessionUsageCost", sessionUsageCost, { cost: { total: 2.5 } }), call("sessionUsageCost", sessionUsageCost, {}),
]);
