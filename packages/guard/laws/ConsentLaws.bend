# The spec of orch-guard: the laws its model must keep. Written before the code it governs.
# ConsentProof.bend proves them over Consent.bend; the Rust is held to the model afterwards.
import Base
import ./Consent.bend as C

# ── Identity ───────────────────────────────────────────────────────────────────────────────

# A client's claim about itself changes nothing: the socket decides who is calling.
law identity_ignores_claims:
  for peer: C.Peer
  for claim: C.Claim
  {C.stamp(peer, claim) == C.stamp(peer, C.ClaimNothing{}) : C.Identity}

# Only the human's own connection is the operator. An agent, or anything unplaced, never is,
# whatever it claims.
law operator_is_only_the_human:
  for peer: C.Peer
  for claim: C.Claim
  {C.is_operator(C.stamp(peer, claim)) == C.is_human_peer(peer) : Bool}

# ── Consent ────────────────────────────────────────────────────────────────────────────────

# No key but the human's ever consents: whatever an agent holds or makes, it is refused.
law consent_needs_the_human_key:
  for +challenge: C.Challenge
  for +id: Nat
  for +nonce: Nat
  for +digest: Nat
  for +verified: Bool
  for spent: List<Nat>
  for now: Nat
  {C.is_consent(C.verify(challenge, C.Signature{C.OtherKey{id}, nonce, digest, verified}, spent, now)) == False{} : Bool}

# Presence alone is not consent: the hardware must have verified the user.
law consent_needs_verification:
  for +challenge: C.Challenge
  for +nonce: Nat
  for +digest: Nat
  for spent: List<Nat>
  for now: Nat
  {C.is_consent(C.verify(challenge, C.Signature{C.HumanKey{}, nonce, digest, False{}}, spent, now)) == False{} : Bool}

# A consent covers one action: a signature over any other digest is refused.
law consent_binds_the_action:
  for +nonce: Nat
  for +digest: Nat
  for expires: Nat
  for +other: Nat
  for +verified: Bool
  for spent: List<Nat>
  for now: Nat
  {Nat.is_eq(other, digest) == False{} : Bool} -> {C.is_consent(C.verify(C.Challenge{nonce, digest, expires}, C.Signature{C.HumanKey{}, nonce, other, verified}, spent, now)) == False{} : Bool}

# A consent is spent once: the same signature, presented again, is refused as a replay.
law consent_is_single_use:
  for challenge: C.Challenge
  for signature: C.Signature
  for spent: List<Nat>
  for now: Nat
  for later: Nat
  {C.is_consent(C.verify(challenge, signature, C.spend(signature, spent), later)) == False{} : Bool}

# A challenge orch-guard never issued is never consented to.
law consent_needs_an_issued_challenge:
  for signature: C.Signature
  for nonce: Nat
  for digest: Nat
  for expires: Nat
  for spent: List<Nat>
  for now: Nat
  {Nat.is_eq(nonce, C.nonce_of(signature)) == False{} : Bool} -> {C.is_consent(C.verify(C.Challenge{nonce, digest, expires}, signature, spent, now)) == False{} : Bool}

# ── Grants ─────────────────────────────────────────────────────────────────────────────────

# With proof required, no agent and nothing unplaced ever decides a grant, consent or not.
law grant_never_by_an_agent:
  for agent: Nat
  for verdict: C.Verdict
  for digest: Nat
  {C.decide_grant(True{}, C.IdAgent{agent}, verdict, digest) == C.Blocked{} : C.Gate}

law grant_never_by_nobody:
  for verdict: C.Verdict
  for digest: Nat
  {C.decide_grant(True{}, C.IdNobody{}, verdict, digest) == C.Blocked{} : C.Gate}

# With proof required, even the human is blocked without consent to this exact decision.
law grant_needs_consent:
  for why: C.Refusal
  for digest: Nat
  {C.decide_grant(True{}, C.IdHuman{}, C.Refused{why}, digest) == C.Blocked{} : C.Gate}

# The human with consent to this decision is let through.
law grant_human_with_consent:
  for digest: Nat
  {C.decide_grant(True{}, C.IdHuman{}, C.Consented{digest}, digest) == C.Allowed{} : C.Gate}
