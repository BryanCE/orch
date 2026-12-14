import { call, printCalls } from "../../calls.ts";
import { atShellPrompt } from "../../../../src/shared/shell-prompt.ts";
import type { ForegroundProcesses } from "../../../../src/types/backend.ts";

const cases: ForegroundProcesses[] = [
  { shellPid: 10, foregroundPid: 10, processes: ["node"] },
  { shellPid: 10, foregroundPid: 11, processes: ["bash"] },
  { shellPid: null, foregroundPid: null, processes: ["-BASH.EXE"] },
  { shellPid: null, foregroundPid: null, processes: ["/bin/zsh", "pwsh"] },
  { shellPid: null, foregroundPid: null, processes: ["ssh"] },
  { shellPid: null, foregroundPid: null, processes: [] },
  { shellPid: 4, foregroundPid: null, processes: ["C:\\Windows\\System32\\cmd.exe"] },
  { shellPid: null, foregroundPid: 4, processes: ["模型"] },
];

printCalls(cases.map((foreground) => call("atShellPrompt", atShellPrompt, foreground)));
