import { call, printCalls } from "../calls.ts";
import { validatePromptSelection, validatePromptSelections, idOptions, withSpinner } from "../../../src/setup/io.ts";
const calls = [
  call("ValidatePromptSelection", validatePromptSelection, "a", ["a", "b"]),
  call("ValidatePromptSelection", validatePromptSelection, "x", ["a", "b"]),
  call("ValidatePromptSelections", validatePromptSelections, ["b", "a"], ["a", "b"]),
  call("ValidatePromptSelections", validatePromptSelections, ["x"], ["a", "b"]),
  call("IdOptions", idOptions, ["a", "b"]),
  call("IdOptions", idOptions, []),
  call("withSpinner", withSpinner, "start", "done", async () => await Promise.resolve("result")),
  call("withSpinner", withSpinner, "start", "done", async () => { await Promise.resolve(); throw new Error("failed"); }),
];
printCalls(calls);
