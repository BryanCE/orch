import { call, printCalls } from "../../calls.ts";
import { everywhere, installCommand, posix, repickCommand, signedOutFix } from "../../../../src/shared/prerequisites.ts";

const calls = [
  call("posix", posix, "make install"),
  call("posix", posix, ""),
  call("posix", posix, "模型 setup"),
  call("everywhere", everywhere, "install-tool"),
  call("everywhere", everywhere, ""),
  call("everywhere", everywhere, "工具"),
  call("installCommand", installCommand, {}, false, "linux"),
  call("installCommand", installCommand, { install: { linux: "apt install x", darwin: "brew install x" } }, false, "darwin"),
  call("installCommand", installCommand, { install: { windows: "winget install x" } }, false, "windows"),
  call("installCommand", installCommand, { install: { linux: "nix" } }, true, "linux"),
  call("installCommand", installCommand, { install: { darwin: "brew install x" } }, false, "linux"),
  call("repickCommand", repickCommand, "claude"),
  call("repickCommand", repickCommand, "模型"),
  call("signedOutFix", signedOutFix, "pi", null),
  call("signedOutFix", signedOutFix, "claude", "claude auth login"),
  call("signedOutFix", signedOutFix, "模型", ""),
];

printCalls(calls);
