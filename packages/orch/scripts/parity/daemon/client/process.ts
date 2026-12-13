import { call, printCalls } from "../../calls.ts";
import { daemonEnv, daemonStartRefusal, unprovenLockRefusal } from "../../../../src/daemon/client/process.ts";
import type { DaemonRegistration } from "../../../../src/types/daemon.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
const registration: DaemonRegistration = { orchDir: orchDirAt("/tmp/store"), pid: 42, startToken: "start", osSide: "linux", socket: "/tmp/orch.sock", token: "secret", port: "1234" };
const env: Readonly<Record<string, string | undefined>> = { PATH: "/bin:/project/node_modules/.bin:/usr/bin", KEEP: "yes" };
printCalls([
  call("daemonStartRefusal", daemonStartRefusal, registration),
  call("unprovenLockRefusal", unprovenLockRefusal, orchDirAt("/tmp/store"), 42),
  call("daemonEnv", daemonEnv, env),
]);
