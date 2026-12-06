# How the human approves grants, as src/daemon/server/handlers/grant-signer.ts `setSigner` keeps it
# and src/daemon/server/guard.ts `grantProof` and handlers/grant.ts `decideGrant` read it. It is not
# chosen, off by the human's choice, or a signer: the key whose signature alone approves a grant.
# Not chosen approves nothing. Only the operator chooses. Once a signer is set, nothing changes it or
# turns signing off but an approval it signed, so an approval nobody signed never does.
import Base

# Who asks.
type SignerCaller is Data:
  SignerOperator{}
  SignerNotOperator{}

# What orchd holds: no choice yet, signing off by choice, or a signer.
type Holder is Data:
  SignerHolderNone{}
  SignerHolderOff{}
  SignerHolderSet{}

# The approval of this change orchd holds: none, or one a terminal answer approved with no
# signature. A signed one needs the human's hardware key, which no extractor holds.
type ChangeApproval is Data:
  SignerApprovalNone{}
  SignerApprovalUnsigned{}

# The step asked for.
type Change is Data:
  SignerToOff{}            # turn the signer off
  SignerToKeyed{}          # a new signer, with the key it enrolled
  SignerToUnkeyed{}        # a new signer, before it enrolled a key

type Outcome is Data:
  SignerRefused{}
  SignerNeedsApproval{}
  SignerReady{}
  SignerSet{}

# One step: what orchd answered, and whether the signer it holds changed.
type SignerRow is Data:
  SignerRow{caller: SignerCaller, holder: Holder, approval: ChangeApproval, change: Change, outcome: Outcome, changed: Bool}

def proven(approval: ChangeApproval) -> Bool:
  match approval:
    case SignerApprovalNone{}:
      False{}
    case SignerApprovalUnsigned{}:
      False{}

def after_approval(change: Change) -> Outcome:
  match change:
    case SignerToUnkeyed{}:
      SignerReady{}
    case _:
      SignerSet{}

def gated(ok: Bool, change: Change) -> Outcome:
  match ok:
    case True{}:
      after_approval(change)
    case False{}:
      SignerNeedsApproval{}

def after_holder(holder: Holder, approval: ChangeApproval, change: Change) -> Outcome:
  match holder:
    case SignerHolderNone{}:
      after_approval(change)
    case SignerHolderOff{}:
      after_approval(change)
    case SignerHolderSet{}:
      gated(proven(approval), change)

def decide(caller: SignerCaller, holder: Holder, approval: ChangeApproval, change: Change) -> Outcome:
  match caller:
    case SignerNotOperator{}:
      SignerRefused{}
    case SignerOperator{}:
      after_holder(holder, approval, change)

# Whether setting moves the choice off where it was: choosing off when it is off leaves it.
def moves(holder: Holder, change: Change) -> Bool:
  match holder:
    case SignerHolderOff{}:
      match change:
        case SignerToOff{}:
          False{}
        case _:
          True{}
    case _:
      True{}

# The signer changes exactly when the step sets it somewhere it was not.
def changes(holder: Holder, change: Change, outcome: Outcome) -> Bool:
  match outcome:
    case SignerSet{}:
      moves(holder, change)
    case _:
      False{}

# ── Conformance ────────────────────────────────────────────────────────────────────────────

def show_caller(caller: SignerCaller) -> String:
  match caller:
    case SignerOperator{}:
      "the operator"
    case SignerNotOperator{}:
      "not the operator"

def show_holder(holder: Holder) -> String:
  match holder:
    case SignerHolderNone{}:
      "not chosen"
    case SignerHolderOff{}:
      "signing off"
    case SignerHolderSet{}:
      "a signer set"

def show_approval(approval: ChangeApproval) -> String:
  match approval:
    case SignerApprovalNone{}:
      "no approval"
    case SignerApprovalUnsigned{}:
      "an unsigned approval"

def show_change(change: Change) -> String:
  match change:
    case SignerToOff{}:
      "to off"
    case SignerToKeyed{}:
      "to a keyed signer"
    case SignerToUnkeyed{}:
      "to a signer with no key yet"

def show_outcome(outcome: Outcome) -> String:
  match outcome:
    case SignerRefused{}:
      "refused"
    case SignerNeedsApproval{}:
      "needs approval"
    case SignerReady{}:
      "ready to enroll"
    case SignerSet{}:
      "set"

def show_changed(changed: Bool) -> String:
  match changed:
    case True{}:
      ", the signer changed"
    case False{}:
      ", the signer kept"

def show_input(caller: SignerCaller, holder: Holder, approval: ChangeApproval, change: Change) -> String:
  show_caller(caller) ++ ", " ++ show_holder(holder) ++ ", " ++ show_approval(approval) ++ ", " ++ show_change(change)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+caller: SignerCaller, +holder: Holder, +approval: ChangeApproval, +change: Change, outcome: Outcome, changed: Bool, rest: List<String>) -> List<String>:
  +want_outcome = decide(caller, holder, approval, change)
  +want = show_outcome(want_outcome) ++ show_changed(changes(holder, change, want_outcome))
  +got = show_outcome(outcome) ++ show_changed(changed)
  keep(show_input(caller, holder, approval, change) ++ ": code gives " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<SignerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SignerRow{caller, holder, approval, change, outcome, changed}, rest}:
      check_row(caller, holder, approval, change, outcome, changed, disagreements(rest))

def inputs(rows: List<SignerRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SignerRow{caller, holder, approval, change, _, _}, rest}:
      show_input(caller, holder, approval, change) <> inputs(rest)

def domain_changes(+caller: SignerCaller, +holder: Holder, +approval: ChangeApproval, xs: List<Change>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{change, rest}:
      show_input(caller, holder, approval, change) <> domain_changes(caller, holder, approval, rest)

def domain_approvals(+caller: SignerCaller, +holder: Holder, xs: List<ChangeApproval>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{approval, rest}:
      List.append(&1, String, domain_changes(caller, holder, approval, [SignerToOff{}, SignerToKeyed{}, SignerToUnkeyed{}]), domain_approvals(caller, holder, rest))

def domain_holders(+caller: SignerCaller, xs: List<Holder>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{holder, rest}:
      List.append(&1, String, domain_approvals(caller, holder, [SignerApprovalNone{}, SignerApprovalUnsigned{}]), domain_holders(caller, rest))

def domain_callers(xs: List<SignerCaller>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{caller, rest}:
      List.append(&1, String, domain_holders(caller, [SignerHolderNone{}, SignerHolderOff{}, SignerHolderSet{}]), domain_callers(rest))

# Every caller, from every holder, with every approval, asking every change.
def domain() -> List<String>:
  domain_callers([SignerOperator{}, SignerNotOperator{}])

# ── What each choice admits ───────────────────────────────────────────────────────────────────

# An approval row orchd finds for the action at hand: one nobody signed, or one carrying a signature
# the signer's key never made. A real signature needs the human's hardware key, which no extractor
# holds.
type Approval is Data:
  AdmitUnsigned{}
  AdmitForged{}

# What grantProof answered for one holder and approval, and whether decideGrant took the operator's
# plain terminal approval under that holder.
type AdmitRow is Data:
  AdmitRow{holder: Holder, approval: Approval, admitted: Bool}

type PlainRow is Data:
  PlainRow{holder: Holder, accepted: Bool}

# Not chosen admits nothing; off admits the human's terminal answer, signed or not; a signer admits
# only its own signature, which no approval here carries.
def admits(holder: Holder, approval: Approval) -> Bool:
  match holder:
    case SignerHolderNone{}:
      False{}
    case SignerHolderOff{}:
      True{}
    case SignerHolderSet{}:
      False{}

# The operator's plain approval, with no signature, counts only with signing off.
def plain_accepted(holder: Holder) -> Bool:
  match holder:
    case SignerHolderOff{}:
      True{}
    case _:
      False{}

def show_admit_approval(approval: Approval) -> String:
  match approval:
    case AdmitUnsigned{}:
      "an approval nobody signed"
    case AdmitForged{}:
      "an approval with a forged signature"

def show_yes(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

def check_admit(+holder: Holder, +approval: Approval, admitted: Bool, rest: List<String>) -> List<String>:
  +got = show_yes(admitted)
  +want = show_yes(admits(holder, approval))
  keep(show_holder(holder) ++ ", " ++ show_admit_approval(approval) ++ ": code admits " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def admit_disagreements(rows: List<AdmitRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{AdmitRow{holder, approval, admitted}, rest}:
      check_admit(holder, approval, admitted, admit_disagreements(rest))

def admit_inputs(rows: List<AdmitRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{AdmitRow{holder, approval, _}, rest}:
      (show_holder(holder) ++ ", " ++ show_admit_approval(approval)) <> admit_inputs(rest)

def admit_domain_approvals(+holder: Holder, xs: List<Approval>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{approval, rest}:
      (show_holder(holder) ++ ", " ++ show_admit_approval(approval)) <> admit_domain_approvals(holder, rest)

def admit_domain_holders(xs: List<Holder>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{holder, rest}:
      List.append(&1, String, admit_domain_approvals(holder, [AdmitUnsigned{}, AdmitForged{}]), admit_domain_holders(rest))

# Every holder with every approval.
def admit_domain() -> List<String>:
  admit_domain_holders([SignerHolderNone{}, SignerHolderOff{}, SignerHolderSet{}])

def check_plain(+holder: Holder, accepted: Bool, rest: List<String>) -> List<String>:
  +got = show_yes(accepted)
  +want = show_yes(plain_accepted(holder))
  keep(show_holder(holder) ++ ": code takes the plain approval " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def plain_disagreements(rows: List<PlainRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{PlainRow{holder, accepted}, rest}:
      check_plain(holder, accepted, plain_disagreements(rest))

def plain_inputs(rows: List<PlainRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{PlainRow{holder, _}, rest}:
      show_holder(holder) <> plain_inputs(rest)

# Every holder.
def plain_domain() -> List<String>:
  [show_holder(SignerHolderNone{}), show_holder(SignerHolderOff{}), show_holder(SignerHolderSet{})]

# ── Who is served, and what an approval admits ───────────────────────────────────────────────

# Every handler that decides a grant or the signer.
type Handler is Data:
  HandleApprove{}
  HandleDeny{}
  HandleChallenge{}
  HandleSigned{}
  HandleSetSigner{}
  HandleTest{}

# Whether a handler served a caller that is not the operator.
type OperatorRow is Data:
  OperatorRow{handler: Handler, served: Bool}

def show_handler(handler: Handler) -> String:
  match handler:
    case HandleApprove{}:
      "approving a grant"
    case HandleDeny{}:
      "denying a grant"
    case HandleChallenge{}:
      "issuing a challenge"
    case HandleSigned{}:
      "approving with a signature"
    case HandleSetSigner{}:
      "setting the signer"
    case HandleTest{}:
      "testing the signer"

def operator_disagreements(rows: List<OperatorRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OperatorRow{handler, served}, rest}:
      keep(show_handler(handler) ++ " served a caller that is not the operator", served, operator_disagreements(rest))

def operator_inputs(rows: List<OperatorRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OperatorRow{handler, _}, rest}:
      show_handler(handler) <> operator_inputs(rest)

def operator_domain() -> List<String>:
  [show_handler(HandleApprove{}), show_handler(HandleDeny{}), show_handler(HandleChallenge{}), show_handler(HandleSigned{}), show_handler(HandleSetSigner{}), show_handler(HandleTest{})]

# How an approval is used: asked whether it admits, or spent.
type Use is Data:
  UseAdmit{}
  UseSpend{}

# An approval of one action, used for that action or another, and what the code answered.
type BindRow is Data:
  BindRow{same: Bool, use: Use, result: Bool}

def show_use(use: Use) -> String:
  match use:
    case UseAdmit{}:
      "admitting"
    case UseSpend{}:
      "spending"

def show_same(same: Bool) -> String:
  match same:
    case True{}:
      "its own action"
    case False{}:
      "another action"

def check_bind(+same: Bool, use: Use, result: Bool, rest: List<String>) -> List<String>:
  +got = show_yes(result)
  +want = show_yes(same)
  keep("an approval " ++ show_use(use) ++ " " ++ show_same(same) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

# An approval admits and spends exactly its own action.
def bind_disagreements(rows: List<BindRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{BindRow{same, use, result}, rest}:
      check_bind(same, use, result, bind_disagreements(rest))

def bind_inputs(rows: List<BindRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{BindRow{same, use, _}, rest}:
      (show_use(use) ++ " " ++ show_same(same)) <> bind_inputs(rest)

def bind_domain() -> List<String>:
  [show_use(UseAdmit{}) ++ " " ++ show_same(True{}), show_use(UseSpend{}) ++ " " ++ show_same(True{}), show_use(UseAdmit{}) ++ " " ++ show_same(False{}), show_use(UseSpend{}) ++ " " ++ show_same(False{})]
