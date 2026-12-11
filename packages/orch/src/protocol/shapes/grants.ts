import { GRANT_KIND, KEY_ALGORITHM, SIGNER_KIND } from "../enums.ts";
import { z } from "zod";

export const GRANT_REQUEST = z.object({ id: z.string(), kind: GRANT_KIND, params: z.record(z.string(), z.string()), requestedBy: z.string().nullable(), requestedAt: z.number() }).meta({ id: "GrantRequest" });
/** A refused action, recorded so a human can read what was actually asked for. */
export type GrantRequest = z.infer<typeof GRANT_REQUEST>;

export const ENROLLED_KEY = z.object({ signer: z.string(), algorithm: KEY_ALGORITHM, public_key: z.string(), always_verified: z.boolean() }).meta({ id: "EnrolledKey" });
/** The public half of the human's key, exactly as `garm enroll` prints it. */
export type EnrolledKey = z.infer<typeof ENROLLED_KEY>;

export const SIGNER_VIEW = z.object({ kind: SIGNER_KIND, keyName: z.string() }).meta({ id: "SignerView" });

/** How grants are approved, as a client sees it: orch's own grants, or garm's signer and its key's name. */
export const SIGNING_VIEW = z.union([z.object({ kind: z.literal("orch") }), SIGNER_VIEW]).meta({ id: "SigningView" });

export type SigningView = z.infer<typeof SIGNING_VIEW>;
