import { call, printCalls } from "../calls.ts";
import { formatHostsTable } from "../../../src/commands/host.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { HostLinkView } from "../../../src/protocol/shapes/host.ts";

const hosts: HostLinkView[][] = [
  [],
  [{ name: "local_1", dest: "user@localhost", state: "up", hostId: null, lastSeen: null, reason: null, retryAt: null, attempt: null, greeting: null }],
  [{ name: "café", dest: "user@host", state: "backoff", hostId: null, lastSeen: 0, reason: "connection refusée", retryAt: 12500, attempt: 2, greeting: null }],
  [{ name: "remote", dest: "user@remote", state: "up", hostId: hostIdFrom("host-2"), lastSeen: 1000, reason: null, retryAt: null, attempt: null, greeting: { host: { id: hostIdFrom("host-2"), name: "遠隔", os: "linux" }, version: "1.0.0", commit: "abc" } }],
];
const local = { version: "1.0.0", commit: "abc" };
printCalls(hosts.map((views) => call("formatHostsTable", formatHostsTable, views, local, 10000)));
