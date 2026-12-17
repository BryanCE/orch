// What a host says about itself when another host's orchd links to it: which host it is,
// and which orch build answers there.
import { buildCommit } from "../build-stamp.ts";
import { packageManifest } from "../util.ts";
import type { HostGreeting, HostIdentity } from "../protocol/shapes/host.ts";

export function hostGreeting(host: HostIdentity): HostGreeting {
  return { host, commit: buildCommit(), version: packageManifest().version };
}
