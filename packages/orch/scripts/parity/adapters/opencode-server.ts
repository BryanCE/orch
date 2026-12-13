import { call, printCalls } from "../calls.ts";
import { dataOf, PASSWORD_ENV, recordAt } from "../../../src/adapters/opencode-server.ts";

printCalls([
  call("passwordEnv", () => PASSWORD_ENV),
  call("recordAt", recordAt, { item: { value: 1 } }, "item"),
  call("recordAt", recordAt, { item: null }, "item"),
  call("recordAt", recordAt, null, "item"),
  call("dataOf", dataOf, { data: { id: "session" } }, "/session"),
  call("dataOf", dataOf, { data: null }, "/session"),
  call("dataOf", dataOf, null, "/session"),
]);
