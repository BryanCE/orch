// Which notifiers this machine can deliver through. Probing runs each notifier's availability
// check, which starts processes, so orchd answers it; setup and `orch settings notify` ask.
// Load backend-owned providers before building the choices. The registry import is
// intentionally side-effect-only: notify stays harness-neutral.
import "../../backends/registry.ts";
import { createBuiltinNotifiers } from "../../notify/sinks.ts";
import { notifierRemediation } from "../../notify/remediation.ts";
import type { NotifierChoice } from "../../protocol/shapes/machine.ts";
import type { GlobalSettings } from "../../types/settings.ts";
import type { Machine } from "../../machine.ts";

/** Probe each built-in integration; rejected probes are reported as unavailable. */
export async function probeNotifiers(settings: GlobalSettings | null, getenv: Machine["getenv"], wsl: boolean): Promise<NotifierChoice[]> {
  return Promise.all(createBuiltinNotifiers(getenv).map(async (notifier) => {
    let available = false;
    try {
      available = await notifier.available(settings);
    } catch {
      available = false;
    }
    return {
      id: notifier.id,
      label: notifier.label,
      available,
      remediation: notifierRemediation(notifier.id, wsl, {}, notifier.remediation),
      requiredFields: notifier.metadata.requiredConfig,
    };
  }));
}
