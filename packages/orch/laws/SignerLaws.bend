# The laws of signing: setSigner, grantProof and decideGrant answer what Signer.bend answers; only
# the operator chooses; a signer once set is never changed or turned off without its signature; and
# with nothing chosen, or a signer set, nothing unsigned is ever admitted. Absence never grants.
import Base
import ./Signer.bend as Signer
import ./SignerFacts.bend as Facts

law signer_steps_cover_domain:
  {Signer.inputs(Facts.signer_rows()) == Signer.domain() : List<String>}

law signer_steps_match_model:
  {Signer.disagreements(Facts.signer_rows()) == [] : List<String>}

# No one but the operator gets anywhere.
law signer_needs_the_operator:
  for holder: Signer.Holder
  for approval: Signer.ChangeApproval
  for change: Signer.Change
  {Signer.decide(Signer.SignerNotOperator{}, holder, approval, change) == Signer.SignerRefused{} : Signer.Outcome}

# A set signer, with no approval it signed, stays: the step only records the request it must sign.
law set_signer_needs_its_signature:
  for approval: Signer.ChangeApproval
  for change: Signer.Change
  {Signer.changes(Signer.SignerHolderSet{}, change, Signer.decide(Signer.SignerOperator{}, Signer.SignerHolderSet{}, approval, change)) == False{} : Bool}

law admissions_cover_domain:
  {Signer.admit_inputs(Facts.admit_rows()) == Signer.admit_domain() : List<String>}

law admissions_match_model:
  {Signer.admit_disagreements(Facts.admit_rows()) == [] : List<String>}

law plain_approvals_cover_domain:
  {Signer.plain_inputs(Facts.plain_rows()) == Signer.plain_domain() : List<String>}

law plain_approvals_match_model:
  {Signer.plain_disagreements(Facts.plain_rows()) == [] : List<String>}

# Fail closed: before the human chooses, no approval is admitted, and no plain approval is taken.
law unchosen_admits_nothing:
  for approval: Signer.Approval
  {Signer.admits(Signer.SignerHolderNone{}, approval) == False{} : Bool}

law unchosen_takes_no_plain_approval:
  {Signer.plain_accepted(Signer.SignerHolderNone{}) == False{} : Bool}

# With a signer set, neither an unsigned approval nor a forged one is admitted, and the plain
# approval is refused.
law signer_admits_nothing_unsigned:
  for approval: Signer.Approval
  {Signer.admits(Signer.SignerHolderSet{}, approval) == False{} : Bool}

law signer_takes_no_plain_approval:
  {Signer.plain_accepted(Signer.SignerHolderSet{}) == False{} : Bool}
