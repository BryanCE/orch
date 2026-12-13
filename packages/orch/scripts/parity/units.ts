import * as units from "../../src/units.ts";
import { call, printCalls } from "./calls.ts";

function unitConstants() {
  return units;
}

printCalls([call("unitConstants", unitConstants)]);
