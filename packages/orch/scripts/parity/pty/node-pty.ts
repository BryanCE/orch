import { call, printCalls } from "../calls.ts";
import { nodePtyProvider } from "../../../src/pty/node-pty.ts";
printCalls([call("nodePtyProvider", nodePtyProvider)]);
