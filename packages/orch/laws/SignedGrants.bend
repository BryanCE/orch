# orchd's grant decision, src/policy/grant-gate.ts `grantAllowed`, held to orch-guard's model:
# packages/guard/laws/Consent.bend's `decide_grant`. The action at hand has digest 1; a consent is to
# it, or to another action, 2; a refusal is any of the model's.
import Base
import ../../guard/laws/Consent.bend as C
import ../../guard/laws/Verifier.bend as V

# One decision probe and what grantAllowed answered.
type SignedGrantRow is Data:
  SignedGrantRow{required: Bool, identity: C.Identity, verdict: C.Verdict, gate: C.Gate}

def show_identity(identity: C.Identity) -> String:
  match identity:
    case C.IdHuman{}:
      "the human"
    case C.IdAgent{_}:
      "an agent"
    case C.IdNobody{}:
      "nobody orch knows"

def show_gate(gate: C.Gate) -> String:
  match gate:
    case C.Allowed{}:
      "allowed"
    case C.Blocked{}:
      "blocked"

def show_input(required: Bool, identity: C.Identity, verdict: C.Verdict) -> String:
  "signature required " ++ V.show_bool(required) ++ ", " ++ show_identity(identity) ++ ", " ++ V.show_verdict(verdict)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+required: Bool, +identity: C.Identity, +verdict: C.Verdict, got: C.Gate, rest: List<String>) -> List<String>:
  +said = show_gate(got)
  +meant = show_gate(C.decide_grant(required, identity, verdict, 1n))
  keep(show_input(required, identity, verdict) ++ ": code says " ++ said ++ ", model says " ++ meant, Bool.not(String.eq(said, meant)), rest)

def disagreements(rows: List<SignedGrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SignedGrantRow{required, identity, verdict, got}, rest}:
      check_row(required, identity, verdict, got, disagreements(rest))

def inputs(rows: List<SignedGrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SignedGrantRow{required, identity, verdict, _}, rest}:
      show_input(required, identity, verdict) <> inputs(rest)

def verdicts() -> List<C.Verdict>:
  [C.Consented{1n}, C.Consented{2n}, C.Refused{C.RefuseUnissued{}}, C.Refused{C.RefuseReplay{}}, C.Refused{C.RefuseExpired{}}, C.Refused{C.RefuseOtherAction{}}, C.Refused{C.RefuseOtherKey{}}, C.Refused{C.RefuseUnverified{}}]

def by_verdict(+required: Bool, +identity: C.Identity, xs: List<C.Verdict>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{verdict, rest}:
      show_input(required, identity, verdict) <> by_verdict(required, identity, rest)

def by_identity(+required: Bool, xs: List<C.Identity>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{identity, rest}:
      List.append(&1, String, by_verdict(required, identity, verdicts()), by_identity(required, rest))

def by_required(xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{required, rest}:
      List.append(&1, String, by_identity(required, [C.IdHuman{}, C.IdAgent{7n}, C.IdNobody{}]), by_required(rest))

# Signature required or not, then every identity, then every verdict.
def domain() -> List<String>:
  by_required([True{}, False{}])
