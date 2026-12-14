import { call, printCalls } from "../calls.ts";
import { BACKEND_IDS, PLEXER_IDS, TILE_FIRST_SPLITS } from "../../../src/types/backend.ts";

const calls = [
  call("PLEXER_IDS", () => PLEXER_IDS),
  call("BACKEND_IDS", () => BACKEND_IDS),
  call("TILE_FIRST_SPLITS", () => TILE_FIRST_SPLITS),
];

printCalls(calls);
