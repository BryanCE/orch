import { call, printCalls } from "../calls.ts";
import { nodePipes } from "../../../src/pty/node-pipes.ts";
printCalls([call("nodePipes", (request) => nodePipes.spawn(request), { argv: [], cwd: "/tmp", env: {} })]);
