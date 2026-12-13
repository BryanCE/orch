import { detachByte, splitAtDetach } from "../../../src/cli/detach-key.ts";
import { call, printCalls } from "../calls.ts";

const chunks = [[1, 2, 3], [1, 29, 3], []];
const calls = [
  ...["ctrl-a", "ctrl-]", "ctrl-@", "CTRL-Z", "bad", "ctrl-é"].map((key) => call("detachByte", detachByte, key)),
  ...chunks.map((bytes) => call("splitAtDetach", (chunk: number[], detach: number) => {
    const result = splitAtDetach(Uint8Array.from(chunk), detach);
    return { forward: [...result.forward], detached: result.detached };
  }, bytes, 29)),
];
printCalls(calls);
