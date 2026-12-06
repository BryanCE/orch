# The model of orch-guard (guard/DESIGN.md): who a caller is, whether the human consented, and
# what that lets through. orch-guard's Rust is written to answer what this answers.
import Base

# ── Identity: the socket a call arrives on says who is calling ─────────────────────────────

# What the OS says about a connection: the kernel's peer credentials, and which socket it came in on.
type Peer is Data:
  PeerHuman{}            # the human's own user, outside every agent sandbox
  PeerAgent{agent: Nat}  # a connection on the socket orch-guard handed into this agent's sandbox
  PeerStranger{}         # anything else: another user, a process orch-guard cannot place

# What a client says about itself. orch-guard reads none of it.
type Claim is Data:
  ClaimNothing{}
  ClaimHuman{}
  ClaimAgent{agent: Nat}

# The identity orch-guard stamps on a request before orchd sees it.
type Identity is Data:
  IdHuman{}
  IdAgent{agent: Nat}
  IdNobody{}

def stamp(peer: Peer, claim: Claim) -> Identity:
  match peer:
    case PeerHuman{}:
      IdHuman{}
    case PeerAgent{agent}:
      IdAgent{agent}
    case PeerStranger{}:
      IdNobody{}

def is_operator(identity: Identity) -> Bool:
  match identity:
    case IdHuman{}:
      True{}
    case IdAgent{_}:
      False{}
    case IdNobody{}:
      False{}

def is_human_peer(peer: Peer) -> Bool:
  match peer:
    case PeerHuman{}:
      True{}
    case PeerAgent{_}:
      False{}
    case PeerStranger{}:
      False{}

# ── Consent: a signature the human made, over a challenge orch-guard made ──────────────────

# The key that signed. Only a human using the enrolled hardware key produces HumanKey: that is the
# one assumption the OS and the hardware carry, and everything below is proven on top of it.
type Key is Data:
  HumanKey{}
  OtherKey{id: Nat}

# A signature: the key, the challenge nonce and action digest it covers, and whether the hardware
# verified the user (face, fingerprint, PIN) rather than only sensing presence.
type Signature is Data:
  Signature{key: Key, nonce: Nat, digest: Nat, verified: Bool}

# A challenge orch-guard issued for one action, and when it stops being good.
type Challenge is Data:
  Challenge{nonce: Nat, digest: Nat, expires: Nat}

type Refusal is Data:
  RefuseUnissued{}
  RefuseReplay{}
  RefuseExpired{}
  RefuseOtherAction{}
  RefuseOtherKey{}
  RefuseUnverified{}

type Verdict is Data:
  Consented{digest: Nat}
  Refused{why: Refusal}

def nat_in(+n: Nat, xs: List<Nat>) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{+x, rest}:
      Bool.or(Nat.is_eq(n, x), nat_in(n, rest))

# The checks after the nonce, in order: the challenge is live, the signature covers its action, the
# key is the human's, and the hardware verified the user.
def check_verified(digest: Nat, verified: Bool) -> Verdict:
  match verified:
    case True{}:
      Consented{digest}
    case False{}:
      Refused{RefuseUnverified{}}

def check_key(digest: Nat, key: Key, verified: Bool) -> Verdict:
  match key:
    case HumanKey{}:
      check_verified(digest, verified)
    case OtherKey{_}:
      Refused{RefuseOtherKey{}}

def check_digest(+digest: Nat, same: Bool, key: Key, verified: Bool) -> Verdict:
  match same:
    case True{}:
      check_key(digest, key, verified)
    case False{}:
      Refused{RefuseOtherAction{}}

def check_live(live: Bool, +digest: Nat, signed: Nat, key: Key, verified: Bool) -> Verdict:
  match live:
    case True{}:
      check_digest(digest, Nat.is_eq(signed, digest), key, verified)
    case False{}:
      Refused{RefuseExpired{}}

def nonce_of(signature: Signature) -> Nat:
  match signature:
    case Signature{_, nonce, _, _}:
      nonce

def challenge_nonce(challenge: Challenge) -> Nat:
  match challenge:
    case Challenge{nonce, _, _}:
      nonce

def check_fresh(spent: Bool, challenge: Challenge, signature: Signature, now: Nat) -> Verdict:
  match spent:
    case True{}:
      Refused{RefuseReplay{}}
    case False{}:
      match challenge:
        case Challenge{_, digest, expires}:
          match signature:
            case Signature{key, _, signed, verified}:
              check_live(Nat.is_lt(now, expires), digest, signed, key, verified)

def check_issued(issued: Bool, challenge: Challenge, +signature: Signature, spent: List<Nat>, now: Nat) -> Verdict:
  match issued:
    case False{}:
      Refused{RefuseUnissued{}}
    case True{}:
      check_fresh(nat_in(nonce_of(signature), spent), challenge, signature, now)

# orch-guard's verdict on one signature, against the challenge it issued under that nonce (if it
# issued one), the nonces already spent, and the time now.
def verify(+challenge: Challenge, +signature: Signature, spent: List<Nat>, now: Nat) -> Verdict:
  check_issued(Nat.is_eq(challenge_nonce(challenge), nonce_of(signature)), challenge, signature, spent, now)

def is_consent(verdict: Verdict) -> Bool:
  match verdict:
    case Consented{_}:
      True{}
    case Refused{_}:
      False{}

# What a consent spends: its nonce joins the spent list.
def spend(signature: Signature, spent: List<Nat>) -> List<Nat>:
  nonce_of(signature) <> spent

# ── Human-only actions ─────────────────────────────────────────────────────────────────────

type Gate is Data:
  Allowed{}
  Blocked{}

def allow_if(ok: Bool) -> Gate:
  match ok:
    case True{}:
      Allowed{}
    case False{}:
      Blocked{}

def consented_to(verdict: Verdict, +digest: Nat) -> Bool:
  match verdict:
    case Consented{signed}:
      Nat.is_eq(signed, digest)
    case Refused{_}:
      False{}

# Deciding a grant. With proof required, it takes the human's identity and the human's consent to
# this exact decision. With proof off, orch does what it does today: the operator decides.
def decide_grant(required: Bool, identity: Identity, verdict: Verdict, +digest: Nat) -> Gate:
  match required:
    case True{}:
      allow_if(Bool.and(is_operator(identity), consented_to(verdict, digest)))
    case False{}:
      allow_if(is_operator(identity))
