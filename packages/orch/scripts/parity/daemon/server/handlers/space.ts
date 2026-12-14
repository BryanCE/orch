#!/usr/bin/env bun
/** Records the spaces visible from the seeded daemon state. */
import { spaceListings } from "../../../../../src/daemon/server/handlers/space.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  call("spaceListings", () => spaceListings(state)),
]);
