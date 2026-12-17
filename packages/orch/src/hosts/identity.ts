// This machine's identity: its hashed machine id, read from the file or the OS tool that holds
// it. Reading it starts `reg` or `ioreg`, so only orchd asks, at its first need; a client gets the host from orchd.
import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { hostIdFrom } from "../host.ts";
import type { Host, HostId, HostOs } from "../types/host.ts";
import type { Here, HostIdentity } from "../protocol/shapes/host.ts";

/** Number of hex characters in a published host identity. */
const HOST_ID_HEX_LENGTH = 32;

/** Where each OS keeps the id it minted for this machine at install. */
const LINUX_MACHINE_ID_FILES = ["/etc/machine-id", "/var/lib/dbus/machine-id"];

function linuxMachineId(): string | null {
  for (const file of LINUX_MACHINE_ID_FILES) {
    try {
      const id = readFileSync(file, "utf8").trim();
      if (id) return id;
    } catch { /* the next file, or none */ }
  }
  return null;
}

/** Windows' machine id, read with `reg`: `reg` on Windows, `reg.exe` from inside WSL. */
function windowsMachineId(command = "reg"): string | null {
  const out = execFileSync(command, ["query", "HKLM\\SOFTWARE\\Microsoft\\Cryptography", "/v", "MachineGuid"], { encoding: "utf8", windowsHide: true });
  return /MachineGuid\s+REG_SZ\s+(\S+)/.exec(out)?.[1] ?? null;
}

function darwinMachineId(): string | null {
  const out = execFileSync("ioreg", ["-rd1", "-c", "IOPlatformExpertDevice"], { encoding: "utf8" });
  return /"IOPlatformUUID"\s*=\s*"([^"]+)"/.exec(out)?.[1] ?? null;
}

/** A machine id as orch publishes it: hashed, so the raw id other software keys on never leaves the box. */
function publishedHostId(machine: string): HostId {
  return hostIdFrom(createHash("sha256").update(`orch-host:${machine}`).digest("hex").slice(0, HOST_ID_HEX_LENGTH));
}

function machineId(os: HostOs): string {
  const id = os === "linux" ? linuxMachineId() : os === "windows" ? windowsMachineId() : darwinMachineId();
  if (id === null) {
    throw new Error(os === "linux"
      ? `orch cannot tell which machine this is: ${LINUX_MACHINE_ID_FILES.join(" and ")} are missing or empty. Run systemd-machine-id-setup.`
      : `orch cannot tell which machine this is: the ${os} machine id is unreadable.`);
  }
  return id;
}

function identify(host: Host, hostname: () => string): HostIdentity {
  const name = hostname();
  return { id: publishedHostId(machineId(host.os)), name: host.wsl ? `${name}-wsl` : name, os: host.os };
}

function boxOf(host: Host, id: HostId): ReadonlySet<HostId> {
  const box = new Set<HostId>([id]);
  if (host.wsl) {
    try {
      const windows = windowsMachineId("reg.exe");
      if (windows !== null) box.add(publishedHostId(windows));
    } catch { /* interop off: the Windows side is not reachable from here */ }
  }
  return box;
}

/** The Here that reads the machine the first time each part is asked for, and answers that read
 *  after. A root builds it once; the reads start `reg` or `ioreg`, so nothing runs until a caller
 *  needs the answer. A WSL distro answers with its own id and a name that says it is WSL. */
export function rememberHere(host: Host, hostname: () => string): Here {
  let identity: HostIdentity | undefined;
  let box: ReadonlySet<HostId> | undefined;
  const identityOnce = (): HostIdentity => identity ??= identify(host, hostname);
  return {
    get host() { return identityOnce(); },
    get box() { return box ??= boxOf(host, identityOnce().id); },
  };
}
