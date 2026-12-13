import { call, printCalls } from "../calls.ts";
import { plexerExecOptions, DEFAULT_TOOL_RETRY, toolOutputText, toolErrorDetail, runTool, runToolBestEffort, observeToolExec } from "../../../src/backends/tool-exec.ts";

printCalls([
  call("observeToolExec", (observer: (exec: { binary: string }) => void) => { observeToolExec(observer); return "registered"; }, () => undefined),
  call("plexerExecOptions", plexerExecOptions),
  call("plexerExecOptions", plexerExecOptions, 17),
  call("toolOutputText", toolOutputText, "text"),
  call("toolOutputText", toolOutputText, 12),
  call("toolOutputText", toolOutputText, { ok: true }),
  call("toolOutputText", toolOutputText, undefined),
  call("toolErrorDetail", toolErrorDetail, { status: 2, stderr: " bad ", stdout: " out ", message: "failed" }),
  call("toolErrorDetail", toolErrorDetail, { stdout: "", message: "failed" }),
  call("toolErrorDetail", toolErrorDetail, "failed"),
  call("defaultRetry", () => DEFAULT_TOOL_RETRY),
  call("runTool", (binary: string, args: readonly string[]) => runTool(binary, args, { attempts: 1, delayMs: 0, backoff: 1 }, undefined, () => "output"), "tool", ["arg"]),
  call("runToolBestEffort", (binary: string, args: readonly string[]) => runToolBestEffort(binary, args, { attempts: 1, delayMs: 0, backoff: 1 }, undefined, () => "output"), "tool", ["arg"]),
]);
