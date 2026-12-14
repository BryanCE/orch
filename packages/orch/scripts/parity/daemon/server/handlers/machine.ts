#!/usr/bin/env bun
/** SKIP: machine exports probe or change host-local integrations, not stable store-backed handler answers. */
import { printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([]);
