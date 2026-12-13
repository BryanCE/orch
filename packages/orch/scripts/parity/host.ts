import { call, printCalls } from "./calls.ts";
import { hostIdFrom, isHostOs, hostOsOf, hostOs, hostShell, hostShellDialect, isWsl, isNixOs, detectHost } from "../../src/host.ts";
const calls = [
  ...["host-1", "", " x "].map((id) => call("hostIdFrom", hostIdFrom, id)),
  ...["linux", "windows", "darwin", "other"].map((os) => call("isHostOs", isHostOs, os)),
  ...(["linux", "win32", "darwin"] satisfies NodeJS.Platform[]).map((platform) => call("hostOsOf", hostOsOf, platform)),
  call("hostOs", () => hostOs()),
  call("hostShell", hostShell),
  call("hostShellDialect", hostShellDialect),
  ...[{release:"Microsoft",wslDistro:""},{release:"Linux",wslDistro:"Ubuntu"},{release:"Linux",wslDistro:""}].map((input) => call("isWsl", isWsl, input)),
  call("isNixOs", isNixOs),
  call("detectHost", detectHost),
];
printCalls(calls);
