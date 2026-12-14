import { call, printCalls } from "../calls.ts";
import { authorizedIn, reportedOrch } from "../../../src/shared/host-authorize.ts";

const calls = [
  ...[
    "orch's key is authorized here.",
    "  orch's key is authorized here.  ",
    "other output\norch's key is authorized here.\n",
    "orch’s key is authorized here.",
    "",
    "orch's key is authorized here-ish.",
  ].map((output) => call("authorizedIn", authorizedIn, output)),
  ...[
    "orch=/opt/orch",
    "other\norch=/old\norch=/new",
    "orch=\norch=/old",
    "orch=",
    "orch= /opt/模型 ",
    "no report",
  ].map((output) => call("reportedOrch", reportedOrch, output)),
];

printCalls(calls);
