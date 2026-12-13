import { atShellPrompt } from "../../../src/shared/shell-prompt.ts";
import { call,printCalls } from "../calls.ts";
printCalls([call("atShellPrompt",atShellPrompt,{shellPid:2,foregroundPid:2,processes:[]}),call("atShellPrompt",atShellPrompt,{shellPid:2,foregroundPid:3,processes:["bash"]}),call("atShellPrompt",atShellPrompt,{shellPid:null,foregroundPid:null,processes:["-BASH.EXE","zsh"]}),call("atShellPrompt",atShellPrompt,{shellPid:null,foregroundPid:null,processes:["ssh"]}),call("atShellPrompt",atShellPrompt,{shellPid:null,foregroundPid:null,processes:[]})]);
