import { hostIdFrom } from "../../src/host.ts";
import type { HostId, HostOs } from "../../src/types/host.ts";
import type { Here, HostIdentity } from "../../src/protocol/shapes/host.ts";
import type { HostedProcess } from "../../src/protocol/shapes/caller.ts";

/** A host a fixture names: an id minted the way a stored row or a wire value is. */
export function testHost(id: string, name = id, os: HostOs = "linux"): HostIdentity {
  return { id: hostIdFrom(id), name, os };
}

/** The host a test's orchd runs on. No test reads the machine for it. */
export const TEST_HOST: HostIdentity = testHost("this-host");

/** {@link TEST_HOST} as orchd's root hands it down: the OS of the test run answers for its pids. */
export const TEST_HERE: Here = { host: TEST_HOST, box: new Set([TEST_HOST.id]) };

/** A process on a host: the test's own host unless the fixture names another. */
export function hosted(pid: number, startToken: string | null = null, host: HostId = TEST_HOST.id): HostedProcess {
  return { host, pid, startToken };
}
