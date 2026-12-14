import { call, printCalls } from "../calls.ts";
import { timeoutMs } from "../../../src/commands/machine.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { inMemorySettingsManager } from "../../../src/settings/manager.ts";
import { settingsPath } from "../../../src/settings/schema.ts";

const services = { settings: inMemorySettingsManager(null, settingsPath(orchDirAt("/tmp/orch"))) };

printCalls([
  call("timeoutMs", timeoutMs, services, "machine_ms"),
  call("timeoutMs", timeoutMs, services, "adapter_command_ms"),
  call("timeoutMs", timeoutMs, services, "wait_ms"),
  call("timeoutMs", timeoutMs, services, "reset_ready_ms"),
]);
