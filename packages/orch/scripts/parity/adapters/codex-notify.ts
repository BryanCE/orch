// parity: live
import { call, printCalls } from "../calls.ts";
import { codexNotifyArgv, codexNotifyShimPath, editCodexNotifyConfig } from "../../../src/adapters/codex-notify.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";

const scope = { orchDir: orchDirAt("/orch"), readOnly: ["/transcripts"] };
const argv = ["node", "/shim path.js"];
printCalls([
  call("codexNotifyShimPath", codexNotifyShimPath, "/package root"),
  call("codexNotifyArgv", codexNotifyArgv, "/shim path.js", "node", scope),
  call("editCodexNotifyConfig", editCodexNotifyConfig, "", argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, "notify = []\n", argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, 'notify = ["old/codex-notify.js"]\n', argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, 'notify = ["node", "/shim/codex-notify.js"]\n', ["node", "/shim/codex-notify.js"]),
  call("editCodexNotifyConfig", editCodexNotifyConfig, 'notify = ["foreign"]\n', argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, "notify = [\n", argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, "notify = []\nnotify = []\n", argv),
  call("editCodexNotifyConfig", editCodexNotifyConfig, "# comment\n[table]\nnotify = []\n", argv),
]);
