import { expect, test } from "bun:test";
import { machineValues, machineValuesIn } from "../scripts/parity-machine.ts";

test("a case file holding the host id or a session id is found", () => {
  const values = machineValues({ CLAUDE_CODE_SESSION_ID: "dfd7647f-session", PATH: "/bin" });
  expect(values).toContain("dfd7647f-session");
  expect(machineValuesIn('{"sessionId":"dfd7647f-session"}', values)).toEqual(["dfd7647f-session"]);
  expect(machineValuesIn('{"sessionId":"session-1"}', values)).toEqual([]);
});
