import { callerCredential, sessionProcessPid } from "../../../src/identity/credential.ts";
import type { CallerSession } from "../../../src/protocol/shapes/caller.ts";
import { LAUNCH_ENV } from "../../../src/identity/launch.ts";
import { harnessSessionEnvs } from "../../../src/shared/session-env.ts";
import { call, printCalls } from "../calls.ts";

const sessionEnv = harnessSessionEnvs().find((env) => env.marker !== undefined && env.sessionPid !== undefined);
if (sessionEnv?.marker === undefined || sessionEnv.sessionPid === undefined) {
  throw new Error("no generated harness session env with a marker and pid");
}
const envCases: Record<string, string>[] = [
  { [sessionEnv.marker]: "active", [sessionEnv.sessionPid]: "1234" },
  { [LAUNCH_ENV]: "0123456789", [sessionEnv.marker]: "active", [sessionEnv.sessionId ?? ""]: "session-1", [sessionEnv.sessionPid]: "1234" },
];
function withEnv<T>(values: Record<string, string>, run: () => T): T {
  const names = new Set([...Object.keys(process.env), ...Object.keys(values)]);
  const previous = new Map([...names].map((name) => [name, process.env[name]]));
  for (const name of names) delete process.env[name];
  Object.assign(process.env, values);
  try { return run(); }
  finally {
    for (const name of names) delete process.env[name];
    for (const [name, value] of previous) if (value !== undefined) process.env[name] = value;
  }
}
const session: CallerSession = { harnessId: "pi", sessionId: "session-1", pid: 1234 };
printCalls([
  ...envCases.map((values) => call("callerCredential", (env: Record<string, string>) => withEnv(env, callerCredential), values)),
  call("sessionProcessPid", sessionProcessPid, session),
]);
