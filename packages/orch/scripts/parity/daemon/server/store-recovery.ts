#!/usr/bin/env bun
/** Records reopening the seeded store and dropping bridge links. */
import { reopenReplacedStore } from "../../../../src/daemon/server/store-recovery.ts";
import type { OrchDir } from "../../../../src/types/core.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir, state } = seededState();

printCalls([
  call("reopenReplacedStore", (directory: OrchDir) => reopenReplacedStore(directory, state.services.logger), orchDir),
]);
