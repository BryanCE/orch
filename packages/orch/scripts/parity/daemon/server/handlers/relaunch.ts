#!/usr/bin/env bun
/** SKIP: every relaunch path controls a running agent process, terminal or plexer. */
import { printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([]);
