#!/usr/bin/env bun
/** SKIP: worktree review requires a repository and invokes git against the agent's worktree. */
import { printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([]);
