import { confirm, isCancel } from "@clack/prompts";
import type { Services } from "../types/services.ts";
import { renderGrantRequest } from "../policy/grant-sentence.ts";
import { readRpc, writeRpc } from "./daemon.ts";
import { die } from "./target.ts";
import { parseCommand } from "./registry.ts";
import { usageError } from "../cli/usage.ts";
import type { GrantRequest } from "../types/store.ts";
import { countOf, errorMessage } from "../util.ts";
import { currentSigning, signGrant } from "./signer.ts";

/**
 * Approve actions an agent asked for and was refused.
 *
 * With a signer set, approving is signing: orch-guard shows the action from the
 * bytes it signs and asks for the PIN on this terminal, and orchd records the
 * approval only when the signature verifies. With none set, the gate is the
 * terminal: an agent reaches orch through a pipe and cannot answer a prompt on
 * one, so an answer here is evidence a human was present. Either way a
 * non-interactive run refuses instead of defaulting to yes. The request id is
 * NOT a secret and is not what makes this safe: it is printed to the agent too,
 * and its job is to bind an answer to one exact action.
 */

function writeLine(text: string): void {
  process.stdout.write(`${text}\n`);
}

function listRequests(requests: readonly GrantRequest[]): void {
  writeLine(`\n${countOf(requests.length, "request")} awaiting approval:\n`);
  for (const request of requests) writeLine(`${renderGrantRequest(request)}\n`);
}

/** Approve `request`: with a signature when a signer is set, else by the answer just given. */
async function approve(services: Services, request: GrantRequest, signed: boolean): Promise<number | null> {
  if (!signed) return (await writeRpc(services, "grant", { target: request.id, decision: "approve" })).expiresAt;
  try {
    return await signGrant(services, request.id);
  } catch (error: unknown) {
    die(`grant ${request.id} is not approved: ${errorMessage(error)}`);
  }
}

async function reviewRequest(services: Services, request: GrantRequest, signed: boolean): Promise<void> {
  writeLine(`\n${renderGrantRequest(request)}\n`);
  const answer = await confirm({ message: "Approve this exact action?", initialValue: false });
  if (isCancel(answer) || answer !== true) {
    await writeRpc(services, "grant", { target: request.id, decision: "deny" });
    writeLine(`denied ${request.id}.`);
    return;
  }
  const expiresAt = await approve(services, request, signed);
  const minutes = Math.round(((expiresAt ?? Date.now()) - Date.now()) / 60_000);
  writeLine(`granted ${request.id} - one use, expires in ${minutes}m. The agent may now retry that exact command.`);
}

/** Sign a request that approves nothing, then have orchd use it once as it uses a real grant. */
async function testSignature(services: Services): Promise<void> {
  if (!process.stdin.isTTY) die("orch grant test asks for your PIN: run it in your own terminal.");
  const asked = await writeRpc(services, "grant-test", { test: null });
  if (asked.state !== "asked") die("orchd did not start the test: run orch grant test again.");
  writeLine(`Testing your ${asked.signer} signer. orch-guard asks for your PIN; this approves nothing.`);
  try {
    await signGrant(services, asked.requestId);
  } catch (error: unknown) {
    die(`✗ your signature was not accepted: ${errorMessage(error)}`);
  }
  writeLine("✓ orchd checked your signature against your key");
  const used = await writeRpc(services, "grant-test", { test: asked.test });
  if (used.state !== "used" || !used.accepted) die("✗ orchd took your signature but refused the approval when it came to use it: report this, it is a bug in orch.");
  writeLine("✓ the signed approval was used once, as a real grant is");
  writeLine(`Your ${asked.signer} signer works.`);
}

export async function cmdGrant(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("grant", args);
  const { command, positional } = invocation;
  if (command.name === "test") {
    if (positional.length > 0) throw usageError(invocation);
    return testSignature(services);
  }
  if (positional.length > (command.name === "list" ? 0 : 1)) throw usageError(invocation);
  const requested = positional[0];
  const requests = (await readRpc(services, "grants", undefined)).requests;
  if (requests.length === 0) {
    writeLine("No requests are awaiting approval.");
    return;
  }
  if (command.name === "list") {
    listRequests(requests);
    return;
  }
  if (!process.stdin.isTTY) {
    listRequests(requests);
    die("approving needs a terminal: open one and run 'orch grant <id>' yourself. No flag answers this prompt.");
  }
  const named = requested ? requests.find((request) => request.id === requested) ?? null : null;
  if (requested && !named) die(`no pending request ${requested}; 'orch grant list' shows what is waiting.`);
  const signing = await currentSigning(services).catch((error: unknown) => die(errorMessage(error)));
  // Not chosen: orchd refuses the plain approval and says to choose.
  const signed = signing !== null && signing.kind !== "off";
  for (const request of named ? [named] : requests) await reviewRequest(services, request, signed);
}
