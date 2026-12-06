# The proofs of ConsentLaws.bend, over the model in Consent.bend.
import Base
import ./Consent.bend as C
import ./ConsentLaws.bend as Laws

# Every Nat equals itself, as `Nat.is_eq` answers it.
def eq_refl(a: Nat) -> {True{} == Nat.is_eq(a, a) : Bool}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      eq_refl(p)

# ── The refusal chain ──────────────────────────────────────────────────────────────────────
# verify runs its checks in order: issued, fresh, live, then the rest. A law that says some
# signature never consents proves only that the rest refuses it, for every challenge digest and
# either answer to "is it live"; these carry that through the checks before it.

def fresh_never(spent: Bool, number: Nat, digest: Nat, expires: Nat, key: C.Key, nonce: Nat, signed: Nat, verified: Bool, now: Nat, tail: @live:Bool -> {C.is_consent(C.check_live(live, digest, signed, key, verified)) == False{} : Bool}) -> {C.is_consent(C.check_fresh(spent, C.Challenge{number, digest, expires}, C.Signature{key, nonce, signed, verified}, now)) == False{} : Bool}:
  match spent:
    case True{}:
      {==}
    case False{}:
      tail(Nat.is_lt(now, expires))

def issued_never(issued: Bool, number: Nat, digest: Nat, expires: Nat, key: C.Key, +nonce: Nat, signed: Nat, verified: Bool, spent: List<Nat>, now: Nat, tail: @live:Bool -> {C.is_consent(C.check_live(live, digest, signed, key, verified)) == False{} : Bool}) -> {C.is_consent(C.check_issued(issued, C.Challenge{number, digest, expires}, C.Signature{key, nonce, signed, verified}, spent, now)) == False{} : Bool}:
  match issued:
    case False{}:
      {==}
    case True{}:
      fresh_never(C.nat_in(nonce, spent), number, digest, expires, key, nonce, signed, verified, now, tail)

def other_key_digest(id: Nat, verified: Bool, digest: Nat, same: Bool) -> {C.is_consent(C.check_digest(digest, same, C.OtherKey{id}, verified)) == False{} : Bool}:
  match same:
    case True{}:
      {==}
    case False{}:
      {==}

# The rest refuses a key that is not the human's, whatever the action and liveness.
def other_key_refused(id: Nat, +signed: Nat, verified: Bool, +digest: Nat, live: Bool) -> {C.is_consent(C.check_live(live, digest, signed, C.OtherKey{id}, verified)) == False{} : Bool}:
  match live:
    case True{}:
      other_key_digest(id, verified, digest, Nat.is_eq(signed, digest))
    case False{}:
      {==}

def unverified_digest(digest: Nat, same: Bool) -> {C.is_consent(C.check_digest(digest, same, C.HumanKey{}, False{})) == False{} : Bool}:
  match same:
    case True{}:
      {==}
    case False{}:
      {==}

# The rest refuses a signature the hardware did not verify.
def unverified_refused(+signed: Nat, +digest: Nat, live: Bool) -> {C.is_consent(C.check_live(live, digest, signed, C.HumanKey{}, False{})) == False{} : Bool}:
  match live:
    case True{}:
      unverified_digest(digest, Nat.is_eq(signed, digest))
    case False{}:
      {==}

# ── Identity ───────────────────────────────────────────────────────────────────────────────

def Laws.identity_ignores_claims(peer, claim):
  match peer:
    case C.PeerHuman{}:
      {==}
    case C.PeerAgent{agent}:
      {==}
    case C.PeerStranger{}:
      {==}

def Laws.operator_is_only_the_human(peer, claim):
  match peer:
    case C.PeerHuman{}:
      {==}
    case C.PeerAgent{agent}:
      {==}
    case C.PeerStranger{}:
      {==}

# ── Consent ────────────────────────────────────────────────────────────────────────────────

def Laws.consent_needs_the_human_key(challenge, id, nonce, digest, verified, spent, now):
  match challenge:
    case C.Challenge{+number, +cdigest, expires}:
      issued_never(Nat.is_eq(number, nonce), number, cdigest, expires, C.OtherKey{id}, nonce, digest, verified, spent, now, l => other_key_refused(id, digest, verified, cdigest, l))

def Laws.consent_needs_verification(challenge, nonce, digest, spent, now):
  match challenge:
    case C.Challenge{+number, +cdigest, expires}:
      issued_never(Nat.is_eq(number, nonce), number, cdigest, expires, C.HumanKey{}, nonce, digest, False{}, spent, now, l => unverified_refused(digest, cdigest, l))

# The signature covers `other`, the challenge `digest`, and they differ: the digest check refuses.
def binds_live(digest: Nat, other: Nat, verified: Bool, differ: {Nat.is_eq(other, digest) == False{} : Bool}, live: Bool) -> {C.is_consent(C.check_live(live, digest, other, C.HumanKey{}, verified)) == False{} : Bool}:
  match live:
    case True{}:
      %Equal.sym(Bool, Nat.is_eq(other, digest), False{}, differ) : {C.is_consent(C.check_digest(digest, _, C.HumanKey{}, verified)) == False{} : Bool}
      {==}
    case False{}:
      {==}

def Laws.consent_binds_the_action(nonce, digest, expires, other, verified, spent, now):
  differ => issued_never(Nat.is_eq(nonce, nonce), nonce, digest, expires, C.HumanKey{}, nonce, other, verified, spent, now, l => binds_live(digest, other, verified, differ, l))

# A spent nonce is found in the spent list it was just added to, so the freshness check refuses it.
def replay_issued(issued: Bool, number: Nat, digest: Nat, expires: Nat, key: C.Key, +nonce: Nat, signed: Nat, verified: Bool, spent: List<Nat>, later: Nat) -> {C.is_consent(C.check_issued(issued, C.Challenge{number, digest, expires}, C.Signature{key, nonce, signed, verified}, nonce <> spent, later)) == False{} : Bool}:
  match issued:
    case False{}:
      {==}
    case True{}:
      %eq_refl(nonce) : {C.is_consent(C.check_fresh(Bool.or(_, C.nat_in(nonce, spent)), C.Challenge{number, digest, expires}, C.Signature{key, nonce, signed, verified}, later)) == False{} : Bool}
      {==}

def Laws.consent_is_single_use(challenge, signature, spent, now, later):
  match challenge signature:
    case C.Challenge{+number, digest, expires} C.Signature{key, +nonce, signed, verified}:
      replay_issued(Nat.is_eq(number, nonce), number, digest, expires, key, nonce, signed, verified, spent, later)

def Laws.consent_needs_an_issued_challenge(signature, nonce, digest, expires, spent, now):
  differ =>
    %Equal.sym(Bool, Nat.is_eq(nonce, C.nonce_of(signature)), False{}, differ) : {C.is_consent(C.check_issued(_, C.Challenge{nonce, digest, expires}, signature, spent, now)) == False{} : Bool}
    {==}

# ── Grants ─────────────────────────────────────────────────────────────────────────────────

def Laws.grant_never_by_an_agent(agent, verdict, digest):
  {==}

def Laws.grant_never_by_nobody(verdict, digest):
  {==}

def Laws.grant_needs_consent(why, digest):
  {==}

def Laws.grant_human_with_consent(digest):
  %eq_refl(digest) : {C.allow_if(Bool.and(True{}, _)) == C.Allowed{} : C.Gate}
  {==}
