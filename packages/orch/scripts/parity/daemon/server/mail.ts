#!/usr/bin/env bun
/** Records lead lookups against the seeded store. */
import { leadOf, peerEdge, readMail } from "../../../../src/daemon/server/mail.ts";
import type { OrchSettings } from "../../../../src/types/settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const fleet: Pick<OrchSettings["fleet"], "cross_space"> = { cross_space: false };
printCalls([
  call("leadOf", (id: string) => leadOf(orchDir, id), "worker-a"),
  call("leadOf", (id: string) => leadOf(orchDir, id), "worker-b"),
  call("leadOf", (id: string) => leadOf(orchDir, id), "lead"),
  call("leadOf", (id: string) => leadOf(orchDir, id), "nobody"),
  call("peerEdge", (from: string, target: string) => peerEdge(orchDir, fleet, from, target), "worker-a", "nobody"),
  call("readMail", (credential: { readonly launch: string; readonly session: null; readonly pid: number }, code: string) => readMail(orchDir, credential, code), { launch: "worker-a", session: null, pid: 1 }, "out-2"),
]);
