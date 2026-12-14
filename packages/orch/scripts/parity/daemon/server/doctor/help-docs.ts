#!/usr/bin/env bun
import { checkHelpDocs } from "../../../../../src/daemon/server/doctor/help-docs.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
printCalls([call("checkHelpDocs", () => checkHelpDocs())]);
