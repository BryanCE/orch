#!/usr/bin/env bun
/** SKIP: every pane operation needs a live plexer and an agent's placed pane. */
import { printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([]);
