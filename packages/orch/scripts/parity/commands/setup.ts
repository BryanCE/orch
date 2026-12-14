import { call, printCalls } from "../calls.ts";
import { setupRequiredMessage } from "../../../src/commands/setup.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

printCalls([
  call("setupRequiredMessage", setupRequiredMessage, orchDirAt("/tmp/orch")),
  call("setupRequiredMessage", setupRequiredMessage, orchDirAt("/tmp/模型")),
  call("setupRequiredMessage", setupRequiredMessage, orchDirAt("/")),
  call("setupRequiredMessage", setupRequiredMessage, orchDirAt("")),
]);
