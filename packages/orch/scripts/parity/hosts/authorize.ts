import { call, printCalls } from "../calls.ts";
import { announcesWindows, authorizeArgv, authorizeStep } from "../../../src/hosts/authorize.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import type { HostSettings } from "../../../src/protocol/host-settings.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hostIdFrom } from "../../../src/host.ts";

const links = SETTINGS_DEFAULTS.links;
const posix: HostSettings = { dest: "agent@example.test" };
const windows: HostSettings = { dest: "agent@example.test", shell: "windows" };
const wsl: HostSettings = { dest: "agent@example.test", shell: "wsl" };
const publicKey = "ssh-ed25519 AAAA orch@test";
const origin = hostIdFrom("host-id");
printCalls([
  call("announcesWindows", announcesWindows, null),
  call("announcesWindows", announcesWindows, "SSH-2.0-OpenSSH_for_Windows_9.5"),
  call("announcesWindows", announcesWindows, "SSH-2.0-OpenSSH_9.5"),
  call("authorizeArgv", authorizeArgv, orchDirAt("/tmp/orch"), posix, links, publicKey, origin),
  call("authorizeArgv", authorizeArgv, orchDirAt("/tmp/orch"), { ...windows, port: 2200 }, links, publicKey, origin),
  call("authorizeArgv", authorizeArgv, orchDirAt("/tmp/orch"), wsl, links, publicKey, origin),
  call("authorizeStep", authorizeStep, posix, publicKey, origin),
  call("authorizeStep", authorizeStep, windows, publicKey, origin),
  call("authorizeStep", authorizeStep, wsl, publicKey, origin),
]);
