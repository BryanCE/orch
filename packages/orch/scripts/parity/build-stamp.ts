import { buildCommit } from "../../src/build-stamp.ts";
import { call, printCalls } from "./calls.ts";
printCalls([call("buildCommit", buildCommit)]);
