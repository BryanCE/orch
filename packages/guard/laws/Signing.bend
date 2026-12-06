# How the human approves grants, as orch-guard keeps it: src/grants.rs `State`, reached through
# src/call.rs `answer`. It is not chosen, off by the human's choice, or a signer: the key whose
# signature alone approves a grant. Not chosen approves nothing. Once a signer is set, nothing
# changes it or turns signing off but an approval it signed, so an approval nobody signed never does.
import Base

# What the history holds: no choice yet, signing off by choice, or a signer.
type Holder is Data:
  HolderNone{}
  HolderOff{}
  HolderSet{}

# The approval of this change the history holds: none, one a plain answer approved while signing
# was off, or one the set signer signed.
type ChangeApproval is Data:
  ApprovalNone{}
  ApprovalUnsigned{}
  ApprovalSigned{}

# The step asked for.
type Change is Data:
  ToOff{}            # turn signing off
  ToKeyed{}          # a new signer, with the key it enrolled
  ToUnkeyed{}        # a new signer, before it enrolled a key

type Outcome is Data:
  OutcomeNeedsApproval{}
  OutcomeReady{}
  OutcomeSet{}

# One step: what orch-guard answered, and whether the choice it holds changed.
type SigningRow is Data:
  SigningRow{holder: Holder, approval: ChangeApproval, change: Change, outcome: Outcome, changed: Bool}

def proven(approval: ChangeApproval) -> Bool:
  match approval:
    case ApprovalSigned{}:
      True{}
    case _:
      False{}

def after_approval(change: Change) -> Outcome:
  match change:
    case ToUnkeyed{}:
      OutcomeReady{}
    case _:
      OutcomeSet{}

def gated(ok: Bool, change: Change) -> Outcome:
  match ok:
    case True{}:
      after_approval(change)
    case False{}:
      OutcomeNeedsApproval{}

# Not chosen and off take any choice; a set signer takes one only with an approval it signed.
def decide(holder: Holder, approval: ChangeApproval, change: Change) -> Outcome:
  match holder:
    case HolderSet{}:
      gated(proven(approval), change)
    case _:
      after_approval(change)

# Whether setting moves the choice off where it was: choosing off when it is off leaves it.
def moves(holder: Holder, change: Change) -> Bool:
  match holder:
    case HolderOff{}:
      match change:
        case ToOff{}:
          False{}
        case _:
          True{}
    case _:
      True{}

# The choice changes exactly when the step sets it somewhere it was not.
def changes(holder: Holder, change: Change, outcome: Outcome) -> Bool:
  match outcome:
    case OutcomeSet{}:
      moves(holder, change)
    case _:
      False{}

# ── Conformance ────────────────────────────────────────────────────────────────────────────

def show_holder(holder: Holder) -> String:
  match holder:
    case HolderNone{}:
      "not chosen"
    case HolderOff{}:
      "signing off"
    case HolderSet{}:
      "a signer set"

def show_approval(approval: ChangeApproval) -> String:
  match approval:
    case ApprovalNone{}:
      "no approval"
    case ApprovalUnsigned{}:
      "an unsigned approval"
    case ApprovalSigned{}:
      "an approval the signer signed"

def show_change(change: Change) -> String:
  match change:
    case ToOff{}:
      "to off"
    case ToKeyed{}:
      "to a keyed signer"
    case ToUnkeyed{}:
      "to a signer with no key yet"

def show_outcome(outcome: Outcome) -> String:
  match outcome:
    case OutcomeNeedsApproval{}:
      "needs approval"
    case OutcomeReady{}:
      "ready to enroll"
    case OutcomeSet{}:
      "set"

def show_changed(changed: Bool) -> String:
  match changed:
    case True{}:
      ", the choice changed"
    case False{}:
      ", the choice kept"

def show_input(holder: Holder, approval: ChangeApproval, change: Change) -> String:
  show_holder(holder) ++ ", " ++ show_approval(approval) ++ ", " ++ show_change(change)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+holder: Holder, +approval: ChangeApproval, +change: Change, outcome: Outcome, changed: Bool, rest: List<String>) -> List<String>:
  +want_outcome = decide(holder, approval, change)
  +want = show_outcome(want_outcome) ++ show_changed(changes(holder, change, want_outcome))
  +got = show_outcome(outcome) ++ show_changed(changed)
  keep(show_input(holder, approval, change) ++ ": code gives " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<SigningRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SigningRow{holder, approval, change, outcome, changed}, rest}:
      check_row(holder, approval, change, outcome, changed, disagreements(rest))

def inputs(rows: List<SigningRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SigningRow{holder, approval, change, _, _}, rest}:
      show_input(holder, approval, change) <> inputs(rest)

def domain_changes(+holder: Holder, +approval: ChangeApproval, xs: List<Change>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{change, rest}:
      show_input(holder, approval, change) <> domain_changes(holder, approval, rest)

def domain_approvals(+holder: Holder, xs: List<ChangeApproval>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{approval, rest}:
      List.append(&1, String, domain_changes(holder, approval, [ToOff{}, ToKeyed{}, ToUnkeyed{}]), domain_approvals(holder, rest))

# Every change from every holder, with every approval the history can hold there. Not chosen holds
# none: nothing is approved before the human chooses.
def every_approval() -> List<ChangeApproval>:
  [ApprovalNone{}, ApprovalUnsigned{}, ApprovalSigned{}]

def domain() -> List<String>:
  List.append(&1, String, domain_approvals(HolderNone{}, [ApprovalNone{}]), List.append(&1, String, domain_approvals(HolderOff{}, every_approval()), domain_approvals(HolderSet{}, every_approval())))

# ── What each choice admits ───────────────────────────────────────────────────────────────────

# An approval of the action at hand: one a plain answer gave, or one a signer signed.
type Approval is Data:
  AdmitUnsigned{}
  AdmitSigned{}

# Whether `admit` passed one approval under one holder, and whether a plain approval was taken.
type AdmitRow is Data:
  AdmitRow{holder: Holder, approval: Approval, admitted: Bool}

type PlainRow is Data:
  PlainRow{holder: Holder, accepted: Bool}

# Not chosen admits nothing; off admits every approval; a signer admits only its own signature.
def admits(holder: Holder, approval: Approval) -> Bool:
  match holder:
    case HolderNone{}:
      False{}
    case HolderOff{}:
      True{}
    case HolderSet{}:
      match approval:
        case AdmitSigned{}:
          True{}
        case AdmitUnsigned{}:
          False{}

# A plain approval, with no signature, is taken only with signing off.
def plain_accepted(holder: Holder) -> Bool:
  match holder:
    case HolderOff{}:
      True{}
    case _:
      False{}

def show_admit_approval(approval: Approval) -> String:
  match approval:
    case AdmitUnsigned{}:
      "an approval nobody signed"
    case AdmitSigned{}:
      "an approval the signer signed"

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
      List.append(&1, String, admit_domain_approvals(holder, [AdmitUnsigned{}, AdmitSigned{}]), admit_domain_holders(rest))

# Every holder with every approval.
def admit_domain() -> List<String>:
  admit_domain_holders([HolderNone{}, HolderOff{}, HolderSet{}])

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
  [show_holder(HolderNone{}), show_holder(HolderOff{}), show_holder(HolderSet{})]

# ── What an approval binds ────────────────────────────────────────────────────────────────────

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
