import { fileURLToPath } from "node:url";
import { call, printCalls } from "../calls.ts";
import { hashExtensionFile } from "../../../src/agent/harness-bridge.ts";

const relativeFile = "scripts/parity/agent/harness-bridge.ts";
const file = fileURLToPath(new URL("./harness-bridge.ts", import.meta.url));
printCalls([call("hashExtensionFile", (_path: string) => hashExtensionFile(file), relativeFile)]);
