import { call, printCalls } from "../calls.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { agentLaunchEnv, maySpawnBelow, ORCH_ENV_VARS, workerHeaderContextOf } from "../../../src/policy/spawner.ts";
import type { ResultOf } from "../../../src/protocol/methods.ts";
import type { WorkerPlace } from "../../../src/worker-prompt.ts";

const self: ResultOf<"self"> = { depth: 0, id: null, kind: "operator", space: null, stored: null, view: null };
const withDepth = (depth: number): ResultOf<"self"> => ({ ...self, depth });
const baseSettings = settingsFixtureValue();
const settings = { ...baseSettings, fleet: { ...baseSettings.fleet, max_depth: 3 } };
const place: WorkerPlace = { environment: { cwd: "/tmp/project", branch: "topic" } };
printCalls([
  call("ORCH_ENV_VARS", () => ORCH_ENV_VARS),
  ...[0, 1, 2, 3].map((depth) => call("maySpawnBelow", maySpawnBelow, withDepth(depth), 3)),
  call("workerHeaderContextOf", workerHeaderContextOf, withDepth(0), settings, undefined),
  call("workerHeaderContextOf", workerHeaderContextOf, { ...withDepth(1), id: "agent-1234567890" }, settings, place),
  call("agentLaunchEnv", agentLaunchEnv, { key: "0123456789", orchDir: orchDirAt("/tmp/orch"), project: "/tmp/project", env: { ORCH_SPACE: "space" } }, { ORCH_HARNESS: "pi", ORCH_DIR: "" }),
]);
