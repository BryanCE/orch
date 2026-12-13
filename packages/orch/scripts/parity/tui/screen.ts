import { dim } from "../../../src/tui/screen.ts";
import { call, printCalls } from "../calls.ts";
printCalls([call("dim", dim, "plain"), call("dim", dim, "π")]);
