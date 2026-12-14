// parity: live
import { DEFAULT_RUNTIME, entrypointArgs, ORCH_RUNTIMES, runtimeArgv, runningRuntime, shebangInterpreter } from "../../src/runtime.ts";
import { orchDirAt } from "../../src/orch-dir.ts";
import { call, printCalls } from "./calls.ts";
import type { ShimScope } from "../../src/types/core.ts";
import type { OrchRuntime } from "../../src/runtimes.ts";

const scope: ShimScope = { orchDir: orchDirAt("/tmp/orch"), readOnly: ["/tmp/script", "/tmp/transcript"] };
const runtimes: OrchRuntime[] = ["node", "deno", "bun"];
printCalls([
  call("ORCH_RUNTIMES", () => ORCH_RUNTIMES),
  call("DEFAULT_RUNTIME", () => DEFAULT_RUNTIME),
  call("RunningRuntime", runningRuntime),
  ...runtimes.flatMap((runtime) => [
    call("ShebangInterpreter", shebangInterpreter, runtime),
    call("EntrypointArgs", entrypointArgs, runtime, "/tmp/orch.js", ["status", "--json"]),
    call("RuntimeArgv", runtimeArgv, runtime, "/tmp/shim.mjs", ["event"], scope),
  ]),
]);
