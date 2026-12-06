# W5b: orch's tests run against the real orch-guard

orchd now reaches every grant through `guardOf(orchDir, settings): Guard` in
`packages/orch/src/daemon/server/guard.ts` (read its interface first). orch-guard keeps its
history in `<orchDir>/guard/`, so a test's temp orch dir isolates it. The store functions
`approveGrantRequest`, `recordGrantRequest`, `requestGrant`, `pendingGrantRequest`,
`grantIsApproved`, `spendGrant`, `putGrantSigning`, `deleteGrantsOf`, `grantProof`, `admitHome`
are gone. Map them:

| old | new |
|---|---|
| `putGrantSigning(dir, host, {kind:"off",...})` | `signingOff(dir)` from `test/helpers/signing.ts` |
| `putGrantSigning(dir, host, signer)` | `chooseSigning(dir, "tpm", key)` |
| `recordGrantRequest(dir, action, by)` | `testGuard(dir).request(action, by, false)` |
| `requestGrant(dir, action, by)` | `testGuard(dir).request(action, by, true)` |
| `pendingGrantRequest(dir, id)` | `testGuard(dir).pending().find((r) => r.id === id)` |
| `approveGrantRequest(dir, id, host, ttl)` | `testGuard(dir).approve(id)` |
| `grantIsApproved(dir, action, grantProof(...))` | `testGuard(dir).gate(action, null).granted` |
| `spendGrant(dir, action, by, grantProof(...))` | `testGuard(dir).spend(action, by)` |
| `admitHome(dir, action, actor, proof)` | `testGuard(dir).gate(action, actor)` |
| `assertNewSpaceGranted(..., proof)` | `assertNewSpaceGranted(..., testGuard(dir))` |
| `readSigner(dir)` | `readSigner(dir, SETTINGS_DEFAULTS.grants)` |
| `listGrants(dir)` | `listGrants(dir, SETTINGS_DEFAULTS.grants)` |
| kind `"signer.change"` | `"guard.signing"` |
| a `GrantRequest`'s `actionHash`, a signer's `chosenAt` | gone: drop them |

`ensureHost` before a grant call is no longer needed for grants; keep it only where a test needs
the host row for something else. Paths are under `/home/bryan/orch/packages/orch/`. Never run
`orch`, a build or a migration. Run only the test files named in your task.

## T6 The helpers, the decision tests and the signer tests

Edit `test/preload.ts`: at the end of the file add
```ts
/** The orch-guard the tests run: the one `cargo test` builds in packages/guard, unless named. */
process.env.ORCH_GUARD_BINARY ??= join(import.meta.dir, "..", "..", "guard", "target", "debug", "orch-guard");
```

Rewrite `test/helpers/signing.ts`:
```ts
// How a test's orch-guard approves grants, and a key that signs as the human's. Until a test
// chooses, no grant is approved, as in orchd.
import { createHash, generateKeyPairSync, sign, type KeyObject } from "node:crypto";
import { guardOf, type Guard } from "../../src/daemon/server/guard.ts";
import { SETTINGS_DEFAULTS } from "../../src/settings/schema.ts";
import type { OrchDir } from "../../src/types/core.ts";
import type { EnrolledKey, GrantAction, SignerKind } from "../../src/types/store.ts";

/** The grant system for a test's orch dir, with the default settings. */
export function testGuard(dir: OrchDir): Guard {
  return guardOf(dir, SETTINGS_DEFAULTS.grants);
}

/** Make `to` how grants are approved in `dir`, from not chosen or off, where no signature is asked. */
export function chooseSigning(dir: OrchDir, to: SignerKind | "off", key: EnrolledKey | null): void {
  const step = testGuard(dir).setSigning(to, key);
  if (step.state !== "set") throw new Error(`orch-guard did not set ${to}: ${step.state}`);
}

/** Signing off by the human's choice: a terminal's answer approves a grant. */
export function signingOff(dir: OrchDir): void {
  chooseSigning(dir, "off", null);
}

/** A P-256 key that signs as the human's: its enrolled public half, and its private half. */
export interface HumanKey {
  readonly enrolled: EnrolledKey;
  readonly privateKey: KeyObject;
}

export function humanKey(): HumanKey {
  const { publicKey, privateKey } = generateKeyPairSync("ec", { namedCurve: "P-256" });
  const der = publicKey.export({ type: "spki", format: "der" });
  return { enrolled: { signer: "tpm", algorithm: "ecdsa-p256-sha256", public_key: der.toString("base64"), always_verified: true }, privateKey };
}

/** The signature `orch-guard sign` makes for the challenge `nonce` over `action`, hex: the
 *  message is the consent tag, the nonce and the SHA-256 of the action's canonical bytes
 *  (packages/guard/src/keys.rs `message` and `canonical_action`). */
export function signChallenge(key: HumanKey, nonce: string, action: GrantAction | { readonly kind: string; readonly params: Readonly<Record<string, string>> }): string {
  const fields = Object.keys(action.params).sort().map((name) => [name, action.params[name]]);
  const digest = createHash("sha256").update(JSON.stringify([action.kind, fields])).digest();
  const message = Buffer.concat([Buffer.from("orch-guard consent\0"), Buffer.from(nonce, "hex"), digest]);
  return sign("sha256", message, key.privateKey).toString("hex");
}
```

Port `test/grant-decide.test.ts` and `test/grant-signer.test.ts` with the table above, keeping
every case's meaning. For a set signer use `const human = humanKey(); chooseSigning(dir, "tpm", human.enrolled);`.
A case that needs a signed approval: `const challenge = challengeGrant(dir, SETTINGS_DEFAULTS.grants, { target: id, actorIsOperator: true });` then
`approveSignedGrantRpc(dir, SETTINGS_DEFAULTS.grants, { target: id, nonce: challenge.nonce, signature: signChallenge(human, challenge.nonce, challenge.action), actorIsOperator: true })`.
Add to `test/grant-signer.test.ts` one case, `a set signer turns off only with its own signature`:
set tpm with `human`; `setSigner(... to "off")` → `needs-approval` with `requestId`; sign that
request with `human` as above; `setSigner(... to "off")` again → `{ state: "set", signing: { kind: "off" } }`.
And one, `another key's signature does not turn it off`: same, but sign with a second `humanKey()`;
`approveSignedGrantRpc` throws `not approved`, and `readSigner` still says `tpm`.

Verify: `bun test packages/orch/test/grant-decide.test.ts packages/orch/test/grant-signer.test.ts`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T7 The gate, spawn, reap and doctor tests

Port with the table above, keeping every case's meaning:
- `test/command-lock.test.ts` (L9 import, L89-90).
- `test/spawn-placement.test.ts` (L2, L9, L12, L158-159, and every `grantIsApproved`/`grantProof`/`admitHome` use around L320-425).
- `test/reap-drops-settled-work.test.ts`: reaping no longer touches grants: they stay in orch-guard's history. Rewrite the case `spent and pending grants go; an approval still spendable stays` (L62-78) as `reaping an agent leaves its grants in orch-guard`: off; a request by `"worker"` approved; reap the worker as the file's other cases do; `testGuard(d).gate(action("open"), null).granted` is still `true`. Drop the imports that become unused.
- `test/doctor-checks.test.ts`: `checkGrantSigning(orchDir, settings)` now takes the settings (`OrchSettings | null`); pass the file's settings fixture, or `SETTINGS_DEFAULTS`-built settings the file already uses, and use `chooseSigning`/`signingOff` in place of any `putGrantSigning`. Add a case: `null` settings → status `"skip"`.

Verify: `bun test packages/orch/test/command-lock.test.ts packages/orch/test/spawn-placement.test.ts packages/orch/test/reap-drops-settled-work.test.ts packages/orch/test/doctor-checks.test.ts`
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
