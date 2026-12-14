#!/usr/bin/env bun
import { checkHelpDocs } from "../../../../../src/daemon/server/doctor/help-docs.ts";
import { COMMANDS } from "../../../../../src/commands/registry.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

seededState();
const names = COMMANDS.map((command) => command.name);
printCalls([call("checkHelpDocs", (commandNames: string[]) => checkHelpDocs(), names)]);
