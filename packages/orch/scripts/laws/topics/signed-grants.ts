/** Facts about src/policy/grant-gate.ts: what grantAllowed answers for every probe of
 *  laws/SignedGrants.bend, in the order its domain walks them. */
import { grantAllowed, GUARD_REFUSALS, type GuardRefusal, type GuardVerdict } from "../../../src/policy/grant-gate.ts";
import { bendBool, bendDef, bendList, type FactsFile } from "../bend.ts";

/** The digest of the action at hand, and of another action: 1 and 2 in the model. */
const DIGESTS = { 1: "digest-of-this-action", 2: "digest-of-another-action" } as const;

const REFUSAL_TERMS: Record<GuardRefusal, string> = {
  unissued: "C.RefuseUnissued{}", replay: "C.RefuseReplay{}", expired: "C.RefuseExpired{}",
  "other-action": "C.RefuseOtherAction{}", "other-key": "C.RefuseOtherKey{}", unverified: "C.RefuseUnverified{}",
};

const IDENTITIES = [
  { term: "C.IdHuman{}", operator: true },
  { term: "C.IdAgent{7n}", operator: false },
  { term: "C.IdNobody{}", operator: false },
] as const;

const VERDICTS: readonly { readonly term: string; readonly verdict: GuardVerdict }[] = [
  { term: "C.Consented{1n}", verdict: { consented: DIGESTS[1] } },
  { term: "C.Consented{2n}", verdict: { consented: DIGESTS[2] } },
  ...GUARD_REFUSALS.map((refused) => ({ term: `C.Refused{${REFUSAL_TERMS[refused]}}`, verdict: { refused } })),
];

export function facts(): FactsFile {
  const rows = [true, false].flatMap((required) => IDENTITIES.flatMap((identity) => VERDICTS.map(({ term, verdict }) => {
    const gate = grantAllowed(required, identity.operator, verdict, DIGESTS[1]) ? "C.Allowed{}" : "C.Blocked{}";
    return `SignedGrants.SignedGrantRow{${bendBool(required)}, ${identity.term}, ${term}, ${gate}}`;
  })));
  return { topic: "SignedGrants", imports: ["import ../../guard/laws/Consent.bend as C"], defs: [bendDef("Every grant decision probe, and what grantAllowed answered.", "signed_grant_rows", "List<SignedGrants.SignedGrantRow>", bendList(rows))] };
}
