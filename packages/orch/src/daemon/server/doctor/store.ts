import type { OrchDir } from "../../../types/core.ts";
import { countOf } from "../../../util.ts";
import { inspectStore, storeRebuildRemedy } from "../../../store/connection.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import { STORE_FILE } from "../../../protocol/discovery.ts";

export function checkStore(orchDir: OrchDir): CheckResult {
  const id = "store";
  const label = "Store";
  const store = inspectStore(orchDir);
  switch (store.kind) {
    case "absent":
      return { id, label, status: "warn", detail: `${STORE_FILE} is absent` };
    case "unreadable":
      return { id, label, status: "fail", detail: `cannot open ${STORE_FILE}: ${store.reason}` };
    case "unmigrated":
      return { id, label, status: "fail", detail: `${STORE_FILE} predates orch's migrations. ${storeRebuildRemedy(orchDir)}` };
    case "incomplete":
      return { id, label, status: "fail", detail: `missing store tables: ${store.missingTables.join(", ")}` };
    case "healthy":
      return { id, label, status: "ok", detail: `store healthy at ${countOf(store.appliedMigrations, "applied migration")}` };
    default: {
      const exhaustive: never = store;
      throw new Error(`unknown store inspection ${String(exhaustive)}`);
    }
  }
}
