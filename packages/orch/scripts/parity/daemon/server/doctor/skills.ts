#!/usr/bin/env bun
import { checkSkillLinks } from "../../../../../src/daemon/server/doctor/skills.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

seededState();
printCalls([call("checkSkillLinks", () => checkSkillLinks(null))]);
