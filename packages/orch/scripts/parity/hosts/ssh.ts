import { call, printCalls } from "../calls.ts";
import { LOGIN_SHELL_SLOT, authorizedKeysLine, remoteOrchCommand, sshArgv } from "../../../src/hosts/ssh.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import type { HostSettings } from "../../../src/protocol/host-settings.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hostIdFrom } from "../../../src/host.ts";

const links = SETTINGS_DEFAULTS.links;
const posix: HostSettings = { dest: "agent@example.test" };
const windows: HostSettings = { dest: "agent@example.test", shell: "windows", orch_dir: "D:\\orch" };
const wsl: HostSettings = { dest: "agent@example.test", shell: "wsl", orch_dir: "/srv/orch" };
printCalls([
  call("remoteOrchCommand", remoteOrchCommand, posix, ["host", "serve"]),
  call("remoteOrchCommand", remoteOrchCommand, windows, ["host", "serve"]),
  call("remoteOrchCommand", remoteOrchCommand, wsl, ["host", "serve"]),
  call("remoteOrchCommand", remoteOrchCommand, { ...posix, orch_dir: "/srv/o rch" }, ["host", "serve"]),
  call("remoteOrchCommand", remoteOrchCommand, posix, ["bad;arg"]),
  call("sshArgv", sshArgv, orchDirAt("/tmp/orch"), { ...posix, port: 2200 }, links, ["host", "status"]),
  call("sshArgv", sshArgv, orchDirAt("/tmp/orch"), posix, links, ["bad arg"]),
  call("authorizedKeysLine", authorizedKeysLine, posix, "ssh-ed25519 AAAA orch@test", hostIdFrom("host-id")),
  call("LOGIN_SHELL_SLOT", () => LOGIN_SHELL_SLOT),
]);
