import { recipientFromStatus, recipientLabel } from "../../src/recipient.ts";
import { call, printCalls } from "./calls.ts";

const status = { label: "custom", agent: "claude" };
printCalls([
  call("recipientLabel", recipientLabel, { name: "worker", harness: "claude", multiplexer: "tmux", transportId: "pane-1" }),
  call("recipientLabel", recipientLabel, { name: "worker", harness: null, multiplexer: null, transportId: "key" }),
  call("recipientFromStatus", recipientFromStatus, "agent:key-1", "space", status),
  call("recipientFromStatus", recipientFromStatus, "agent:key-2", "", { label: " ", agent: 4 }),
]);
