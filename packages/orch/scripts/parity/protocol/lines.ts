import { call, printCalls } from "../calls.ts";
import { isStreamMethod } from "../../../src/protocol/lines.ts";

printCalls(["subscribe-events", "watch", "attach", "attach-screen", "daemon-status", "", "é"].map((method) => call("isStreamMethod", isStreamMethod, method)));
