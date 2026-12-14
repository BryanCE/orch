// parity: live
import { call, printCalls } from "../calls.ts";
import { commandIn, hasFixedPath, windowsPath } from "../../../src/policy/command-paths.ts";
const calls=[];
for(const command of ["echo {cwd}","cd /tmp",`tool C:\\work`,"echo ~\\foo","echo relative","x /foo/bar","x \"/foo/bar\""]) calls.push(call("hasFixedPath",hasFixedPath,command));
for(const [dir,distro] of [["/mnt/c/a/b",undefined],["/tmp/a", "Ubuntu"],["relative",undefined], ["/mnt/z",undefined]] as const) calls.push(call("windowsPath",windowsPath,dir,distro));
for(const [command,cwd,distro] of [["{cwd} {wincwd}","/home/a", "Ubuntu"],["{cwd}","/mnt/c/x",undefined]] as const) calls.push(call("commandIn",commandIn,command,cwd,distro));
printCalls(calls);
