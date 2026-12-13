import { call, printCalls } from "../calls.ts";
import { homeDir, expandHome } from "../../../src/shared/home.ts";
const home = "/tmp/home";
printCalls([
  call("homeDir", (value: string) => { process.env.HOME = value; return homeDir(); }, home),
  call("expandHome", (configured: string, value: string) => { process.env.HOME = value; return expandHome(configured); }, "~", home),
  call("expandHome", (configured: string, value: string) => { process.env.HOME = value; return expandHome(configured); }, "~/folder/file", home),
  call("expandHome", (configured: string, value: string) => { process.env.HOME = value; return expandHome(configured); }, "/absolute/path", home),
]);
