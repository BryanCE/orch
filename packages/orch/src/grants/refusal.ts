// Why a grant layer refuses: garm's refusal codes (`Refused::code` in packages/garm/src/grants.rs
// names the same strings), which orch's own grants use too, so a handler reads one kind of refusal.

/** Every refusal code. */
export const GUARD_REFUSAL_CODES = ["unknown", "duplicate", "decided", "not-chosen", "signature-required", "signing-off", "consent", "not-approved", "signing-locked"] as const;
export type GuardRefusalCode = (typeof GUARD_REFUSAL_CODES)[number];

/** A grant call refused: its code, and its reason as the message. */
export class GuardRefusal extends Error {
  constructor(readonly code: GuardRefusalCode, message: string) {
    super(message);
  }
}

