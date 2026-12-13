import { agentEnvironment, environmentStamp, isBlockedSignal } from "../../../src/shared/environment.ts";
import { call, printCalls } from "../calls.ts";
const env = (value: string) => { const old = process.env.ORCH_ENVIRONMENT; process.env.ORCH_ENVIRONMENT = value; try { return agentEnvironment(); } finally { if (old === undefined) delete process.env.ORCH_ENVIRONMENT; else process.env.ORCH_ENVIRONMENT = old; } };
printCalls([
 call("isBlockedSignal", isBlockedSignal, { active: true }), call("isBlockedSignal", isBlockedSignal, { active: 1 }), call("isBlockedSignal", isBlockedSignal, { active: false, label: 4 }),
 call("environmentStamp", environmentStamp, { labels: true, blockedEvent: "blocked" }),
 ...["", "not-json", "{}", '{"labels":true,"blockedEvent":null}', '{"labels":false,"blockedEvent":"x"}'].map(value => call("agentEnvironment", env, value)),
]);
