import { LAUNCH_ENV, launchCredential, readLaunchCredential } from "../../../src/identity/launch.ts";
import { call, printCalls } from "../calls.ts";

const cases: (string | null)[] = [null, "", "0123456789", "malformed"];

function withEnv<T>(value: string | null, run: () => T): T {
  if (value === null) delete process.env[LAUNCH_ENV];
  else process.env[LAUNCH_ENV] = value;
  return run();
}

printCalls(cases.flatMap((value) => [
  call("readLaunchCredential", (env: string | null) => withEnv(env, readLaunchCredential), value),
  call("launchCredential", (env: string | null) => withEnv(env, launchCredential), value),
]));
