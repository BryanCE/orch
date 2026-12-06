# The probes orch-guard's verifier is held to Consent.bend with. One challenge, issued under nonce 5
# for action 1 and good until 10, met by every signature the probes can make: either key, the issued
# nonce or another, the issued action or another, verified or not, against no spent nonces, the
# issued one spent, or another spent, at a time it is live and the time it expires.
import Base
import ./Consent.bend as C

# One probe and the verdict the Rust verifier gave it. examples/facts.rs writes them. `spent` names
# the spent nonces by case: 0 none, 1 the issued nonce 5, 2 another nonce 6.
type VerifierRow is Data:
  VerifierRow{signature: C.Signature, spent: Nat, now: Nat, verdict: C.Verdict}

def challenge() -> C.Challenge:
  C.Challenge{5n, 1n, 10n}

def show_bool(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

def show_key(key: C.Key) -> String:
  match key:
    case C.HumanKey{}:
      "human key"
    case C.OtherKey{id}:
      "key " ++ Nat.show(id)

def show_nats(xs: List<Nat>) -> String:
  match xs:
    case Nil{}:
      ""
    case Con{x, rest}:
      Nat.show(x) ++ " " ++ show_nats(rest)

def show_refusal(why: C.Refusal) -> String:
  match why:
    case C.RefuseUnissued{}:
      "unissued"
    case C.RefuseReplay{}:
      "replay"
    case C.RefuseExpired{}:
      "expired"
    case C.RefuseOtherAction{}:
      "other action"
    case C.RefuseOtherKey{}:
      "other key"
    case C.RefuseUnverified{}:
      "unverified"

def show_verdict(verdict: C.Verdict) -> String:
  match verdict:
    case C.Consented{digest}:
      "consented to " ++ Nat.show(digest)
    case C.Refused{why}:
      "refused: " ++ show_refusal(why)

def show_probe(signature: C.Signature, spent: List<Nat>, now: Nat) -> String:
  match signature:
    case C.Signature{key, nonce, digest, verified}:
      show_key(key) ++ ", nonce " ++ Nat.show(nonce) ++ ", action " ++ Nat.show(digest) ++ ", verified " ++ show_bool(verified) ++ ", spent [ " ++ show_nats(spent) ++ "], now " ++ Nat.show(now)

def spent_case(n: Nat) -> List<Nat>:
  match n:
    case 0n:
      []
    case 1n+p:
      match p:
        case 0n:
          [5n]
        case 1n+_:
          [6n]

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def judge(input: String, got: C.Verdict, want: C.Verdict, rest: List<String>) -> List<String>:
  +said = show_verdict(got)
  +meant = show_verdict(want)
  keep(input ++ ": rust says " ++ said ++ ", model says " ++ meant, Bool.not(String.eq(said, meant)), rest)

def disagreements(rows: List<VerifierRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{VerifierRow{+signature, +spent, +now, got}, rest}:
      judge(show_probe(signature, spent_case(spent), now), got, C.verify(challenge(), signature, spent_case(spent), now), disagreements(rest))

def inputs(rows: List<VerifierRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{VerifierRow{signature, spent, now, _}, rest}:
      show_probe(signature, spent_case(spent), now) <> inputs(rest)

# ── The probe domain, in the order examples/facts.rs walks it ───────────────────────────────

def by_now(+signature: C.Signature, +spent: Nat, nows: List<Nat>) -> List<String>:
  match nows:
    case Nil{}:
      []
    case Con{now, rest}:
      show_probe(signature, spent_case(spent), now) <> by_now(signature, spent, rest)

def by_spent(+signature: C.Signature, cases: List<Nat>) -> List<String>:
  match cases:
    case Nil{}:
      []
    case Con{+spent, rest}:
      List.append(&1, String, by_now(signature, spent, [9n, 10n]), by_spent(signature, rest))

def by_verified(+key: C.Key, +nonce: Nat, +digest: Nat, flags: List<Bool>) -> List<String>:
  match flags:
    case Nil{}:
      []
    case Con{verified, rest}:
      List.append(&1, String, by_spent(C.Signature{key, nonce, digest, verified}, [0n, 1n, 2n]), by_verified(key, nonce, digest, rest))

def by_digest(+key: C.Key, +nonce: Nat, digests: List<Nat>) -> List<String>:
  match digests:
    case Nil{}:
      []
    case Con{digest, rest}:
      List.append(&1, String, by_verified(key, nonce, digest, [True{}, False{}]), by_digest(key, nonce, rest))

def by_nonce(+key: C.Key, nonces: List<Nat>) -> List<String>:
  match nonces:
    case Nil{}:
      []
    case Con{nonce, rest}:
      List.append(&1, String, by_digest(key, nonce, [1n, 2n]), by_nonce(key, rest))

def by_key(keys: List<C.Key>) -> List<String>:
  match keys:
    case Nil{}:
      []
    case Con{key, rest}:
      List.append(&1, String, by_nonce(key, [5n, 6n]), by_key(rest))

# Key, then nonce, action, verified, spent and time: every probe.
def domain() -> List<String>:
  by_key([C.HumanKey{}, C.OtherKey{7n}])
