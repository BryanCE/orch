import { join, relative } from "node:path";
import { call, printCalls } from "../calls.ts";
import { deepestDirectory } from "../../../src/settings/watch.ts";

const argument = process.argv[2];
if (argument === undefined) throw new Error("the parity script takes the directory to work in as its argument");
const root = argument;

/** `deepestDirectory` over paths given relative to the working directory, answered relative to it too. */
function deepestRelative(start: string, floor: string): string | null {
  const found = deepestDirectory(join(root, start), join(root, floor));
  return found === null ? null : relative(root, found) || ".";
}

printCalls([
  call("DeepestDirectory", deepestRelative, "a/b", "."),
  call("DeepestDirectory", deepestRelative, "a/b/c/d", "."),
  call("DeepestDirectory", deepestRelative, "a/b/c", "a"),
  call("DeepestDirectory", deepestRelative, "a", "a"),
  call("DeepestDirectory", deepestRelative, "a/x", "a"),
  call("DeepestDirectory", deepestRelative, "x/y", "a"),
  call("DeepestDirectory", deepestRelative, "x/y", "x"),
  call("DeepestDirectory", deepestRelative, "a", "a/b"),
  call("DeepestDirectory", deepestRelative, "../elsewhere", "."),
]);
