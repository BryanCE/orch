#!/usr/bin/env bun
/** Records the reviews handler over the shared empty-worktree fixture. */
import { reviewsOf } from "../../../../../src/daemon/server/handlers/review.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([await callAsync("reviewsOf", () => reviewsOf(state))]);
