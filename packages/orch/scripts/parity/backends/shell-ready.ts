import { foregroundOf } from "../../../src/backends/shell-ready.ts";
import { call, printCalls } from "../calls.ts";
import type { Backend, BackendHandle, ForegroundProcesses } from "../../../src/types/backend.ts";

const handle: BackendHandle = "h";
const foreground: ForegroundProcesses = { shellPid: 12, foregroundPid: 34, processes: ["sh", "π"] };
const backend = (value: ForegroundProcesses | null): Pick<Backend, "foreground"> => ({
  foreground: value === null ? null : { read: () => value },
});

printCalls([
  call("foregroundOf", foregroundOf, backend(null), handle),
  call("foregroundOf", foregroundOf, backend(foreground), handle),
]);
