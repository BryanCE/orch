import { noTmuxServer } from "../../../../src/backends/tmux/cli.ts";
import { call, printCalls } from "../../calls.ts";

const cases: unknown[] = [
  "no server running on /tmp/tmux",
  "error connecting to /tmp/tmux",
  "permission denied",
  { message: "no server running" },
  { status: 1, stderr: "error connecting to socket" },
  "",
];
printCalls(cases.map((error) => call("noTmuxServer", noTmuxServer, error)));
