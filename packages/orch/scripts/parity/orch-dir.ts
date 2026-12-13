import { call, printCalls } from "./calls.ts";
import { orchDirAt, envOrchDir } from "../../src/orch-dir.ts";
const calls = [
  call("orchDirAt", orchDirAt, "/tmp/orch"),
  call("envOrchDir", (value: string, home: string) => { process.env.ORCH_DIR = value; process.env.HOME = home; return envOrchDir(); }, "/tmp/from-env", "/tmp/home"),
  call("envOrchDir", (value: string, home: string) => { process.env.ORCH_DIR = value; process.env.HOME = home; return envOrchDir(); }, "", "/tmp/home"),
];
printCalls(calls);
