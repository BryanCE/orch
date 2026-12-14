import { call, printCalls } from "../../../calls.ts";
import { notTheHuman } from "../../../../../src/daemon/server/handlers/grant.ts";

printCalls([
  call("notTheHuman", notTheHuman, "g1"),
  call("notTheHuman", notTheHuman, ""),
  call("notTheHuman", notTheHuman, "grant-42"),
  call("notTheHuman", notTheHuman, "模型-α"),
]);
