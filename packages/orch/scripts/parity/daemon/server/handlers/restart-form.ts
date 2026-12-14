#!/usr/bin/env bun
/** SKIP: every restart-form path ends or starts an orchd-held agent process. */
import { printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([]);
