import { call, printCalls, type ParityCall } from "../calls.ts";
import { validatePromptSelection, validatePromptSelections, idOptions, withSpinner } from "../../../src/setup/io.ts";
const calls: ParityCall[] = [
  call("ValidatePromptSelection", validatePromptSelection, "a", ["a", "b"]),
  call("ValidatePromptSelection", validatePromptSelection, "x", ["a", "b"]),
  call("ValidatePromptSelections", validatePromptSelections, ["b", "a"], ["a", "b"]),
  call("ValidatePromptSelections", validatePromptSelections, ["x"], ["a", "b"]),
  call("IdOptions", idOptions, ["a", "b"]),
  call("IdOptions", idOptions, []),
];
/** withSpinner is async: its call is recorded with what it resolved to, or the error it rejected with. */
async function spun(work: () => Promise<string>): Promise<ParityCall> {
  const args = ["start", "done"];
  // The spinner draws on stdout, which carries the recorded calls: its frames are dropped.
  const write = process.stdout.write.bind(process.stdout);
  process.stdout.write = () => true;
  try {
    return { fn: "withSpinner", args, result: await withSpinner("start", "done", work) };
  } catch (error) {
    return { fn: "withSpinner", args, result: { error: error instanceof Error ? error.message : String(error) } };
  } finally {
    process.stdout.write = write;
  }
}
calls.push(await spun(async () => await Promise.resolve("result")));
calls.push(await spun(async () => { await Promise.resolve(); throw new Error("failed"); }));
printCalls(calls);
