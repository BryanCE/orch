// parity: live
import { call, printCalls } from "../calls.ts";
import { hostGreeting } from "../../../src/hosts/greeting.ts";

printCalls([call("hostGreeting", () => hostGreeting())]);
