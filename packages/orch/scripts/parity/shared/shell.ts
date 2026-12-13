import { shellCommand, shellLaunchLine } from "../../../src/shared/shell.ts";
import { call, printCalls } from "../calls.ts";
printCalls([
 call("shellCommand", shellCommand, "posix", ["echo", "a'b", "雪"]), call("shellCommand", shellCommand, "cmd", ["echo", "a\"b"]),
 call("shellLaunchLine", shellLaunchLine, "posix", ["echo", "ok"], { A: "a b" }, ["B", "A"]),
 call("shellLaunchLine", shellLaunchLine, "cmd", ["echo", "ok"], { A: "a b" }, ["B"]),
]);
