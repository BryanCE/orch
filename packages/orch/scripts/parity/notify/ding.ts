import { call, printCalls } from "../calls.ts";
import { soundAvailable, soundTierBinaries } from "../../../src/notify/ding.ts";

printCalls([
  call("soundTierBinaries", soundTierBinaries),
  call("soundAvailable", soundAvailable),
]);
