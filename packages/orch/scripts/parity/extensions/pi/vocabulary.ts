import { call, printCalls } from "../../calls.ts";
import { PI_TOOLS, PI_IDENTITY } from "../../../../extensions/pi/vocabulary.ts";

printCalls([
  call("PI_TOOLS", () => PI_TOOLS),
  call("PI_IDENTITY", () => PI_IDENTITY),
]);
