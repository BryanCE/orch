import { callerSession, HARNESS_SESSION_ENV, harnessSessionEnvs, SHIM_ENV_VARS } from "../../../src/shared/session-env.ts";
import { call, printCalls } from "../calls.ts";

function withEnv(env: Record<string, string>): ReturnType<typeof callerSession> {
  const names = [...new Set([...SHIM_ENV_VARS, ...Object.keys(env)])];
  const saved = new Map(names.map((name) => [name, process.env[name]]));
  for (const name of names) delete process.env[name];
  Object.assign(process.env, env);
  try { return callerSession(); }
  finally {
    for (const name of names) {
      const value = saved.get(name);
      if (value === undefined) delete process.env[name];
      else process.env[name] = value;
    }
  }
}

const environments: Record<string, string>[] = [{}];
for (const declared of Object.values(HARNESS_SESSION_ENV)) {
  environments.push({ [declared.marker]: "present" });
  if ("sessionId" in declared) environments.push({ [declared.marker]: "present", [declared.sessionId]: " session-token " });
  if ("sessionPid" in declared) environments.push({ [declared.marker]: "present", [declared.sessionPid]: "42" });
}
printCalls([
  call("harnessSessionEnvs", harnessSessionEnvs),
  call("shimEnvVars", () => SHIM_ENV_VARS),
  ...environments.map((env) => call("callerSession", withEnv, env)),
]);
