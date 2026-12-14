import { call, printCalls } from "../../calls.ts";
import { starvedDaemonRefusal } from "../../../../src/daemon/client/reach.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
import type { OrchDir } from "../../../../src/types/core.ts";

const refusal = (directory: OrchDir, lockPid: number | null, silence: { stage: "connect" | "response"; timeoutMs: number }): string =>
  starvedDaemonRefusal(directory, lockPid ?? undefined, silence);
const directory = orchDirAt("/tmp/parity-orch");
const unicodeDirectory = orchDirAt("/tmp/工作-orch");

printCalls([
  call("starvedDaemonRefusal", refusal, directory, null, { stage: "connect", timeoutMs: 50 }),
  call("starvedDaemonRefusal", refusal, directory, 123, { stage: "connect", timeoutMs: 1_000 }),
  call("starvedDaemonRefusal", refusal, directory, 0, { stage: "response", timeoutMs: 5_000 }),
  call("starvedDaemonRefusal", refusal, unicodeDirectory, 987654, { stage: "response", timeoutMs: 0 }),
]);
