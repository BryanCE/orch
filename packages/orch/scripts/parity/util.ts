// parity: live
import * as util from "../../src/util.ts";
import { call, printCalls } from "./calls.ts";

const record = { nested: [1, "λ"] };
printCalls([
  call("shellQuote", util.shellQuote, "a'b"),
  call("shellLine", util.shellLine, ["orch", "λ"]),
  call("collapse", util.collapse, "  one\n\t two  "),
  call("errorMessage", util.errorMessage, "failure"),
  call("errnoCode", util.errnoCode, { code: "ENOENT" }),
  call("valueAtPath", util.valueAtPath, record, ["nested", 1]),
  call("isUnknownArray", util.isUnknownArray, [1, "x"]),
  call("isRecord", util.isRecord, record),
  call("definedEnv", util.definedEnv, { A: "x", B: undefined }),
  call("optionalString", util.optionalString, "λ"),
  call("countOf", util.countOf, 2, "agent"),
  call("binaryPath", util.binaryPath, ""),
  call("sessionFilePath", util.sessionFilePath, "C:\\work\\agent.json"),
]);
