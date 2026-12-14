import { GRANT_KIND, KEY_ALGORITHM, SIGNER_KIND } from "../enums.ts";
import { z } from "zod";

export const GRANT_REQUEST = z.strictObject({
  id: z.string().describe("The id of the recorded request."),
  kind: GRANT_KIND,
  params: z.record(z.string(), z.string()).describe("The arguments of the requested action, by name."),
  requestedBy: z.string().nullable().describe("The id of the agent that asked, or null when no agent asked."),
  requestedAt: z.number().describe("When the request was made, as a timestamp."),
}).meta({ id: "GrantRequest", description: "A refused action, recorded so a human can read what was actually asked for." });
export type GrantRequest = z.infer<typeof GRANT_REQUEST>;

export const ENROLLED_KEY = z.strictObject({
  signer: z.string().describe("The name of the signer that holds the key."),
  algorithm: KEY_ALGORITHM,
  public_key: z.string().describe("The public key, as text."),
  always_verified: z.boolean().describe("Whether garm always verifies signatures made with this key."),
}).meta({ id: "EnrolledKey", description: "The public half of the human's key, exactly as `garm enroll` prints it." });
export type EnrolledKey = z.infer<typeof ENROLLED_KEY>;

export const SIGNER_VIEW = z.strictObject({
  kind: SIGNER_KIND.describe("Discriminator: grants are approved by the named signer."),
  keyName: z.string().describe("The name of the key the signer uses."),
}).meta({ id: "SignerView", description: "The signer that proves the human, and the name of its key." });

export const SIGNING_VIEW = z.discriminatedUnion("kind", [
  z.strictObject({ kind: z.literal("orch").describe("Discriminator: grants are approved by orch's own grants.") }).meta({ id: "SigningViewOrch", description: "Grants are approved by orch's own grants." }),
  SIGNER_VIEW,
]).meta({ id: "SigningView", description: "How grants are approved, as a client sees it: orch's own grants, or garm's signer and its key's name." });

export type SigningView = z.infer<typeof SIGNING_VIEW>;
