// parity: live
import { call, printCalls } from "../calls.ts";
import { promptEntry, promptPath } from "../../../src/settings/append-system.ts";

const entries = ["", " \t\n", " first  \n\n second \n", "東京\n", "a\r\nb"];
const paths = ["APPEND_SYSTEM.md", " ./nested/../prompt.md ", "~/notes.md", "/tmp/orch prompt.md"];

printCalls([
  ...entries.map((text) => call("PromptEntry", promptEntry, text)),
  ...paths.map((text) => call("PromptPath", promptPath, "/tmp/project", text)),
]);
