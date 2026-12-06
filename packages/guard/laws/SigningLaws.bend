# The laws of signing: orch-guard sets the choice, admits approvals and takes plain ones exactly as
# Signing.bend answers; a signer once set is never changed or turned off without its signature;
# and with nothing chosen, or a signer set, nothing unsigned is ever admitted. Absence never grants.
import Base
import ./Signing.bend as Signing
import ./SigningFacts.bend as Facts

law signing_steps_cover_domain:
  {Signing.inputs(Facts.signing_rows()) == Signing.domain() : List<String>}

law signing_steps_match_model:
  {Signing.disagreements(Facts.signing_rows()) == [] : List<String>}

# A set signer, with no approval it signed, stays: the step only asks for the approval it must sign.
law set_signer_needs_its_signature:
  for change: Signing.Change
  {Signing.changes(Signing.HolderSet{}, change, Signing.decide(Signing.HolderSet{}, Signing.ApprovalNone{}, change)) == False{} : Bool}

law set_signer_ignores_unsigned_approvals:
  for change: Signing.Change
  {Signing.changes(Signing.HolderSet{}, change, Signing.decide(Signing.HolderSet{}, Signing.ApprovalUnsigned{}, change)) == False{} : Bool}

law admissions_cover_domain:
  {Signing.admit_inputs(Facts.admit_rows()) == Signing.admit_domain() : List<String>}

law admissions_match_model:
  {Signing.admit_disagreements(Facts.admit_rows()) == [] : List<String>}

law plain_approvals_cover_domain:
  {Signing.plain_inputs(Facts.plain_rows()) == Signing.plain_domain() : List<String>}

law plain_approvals_match_model:
  {Signing.plain_disagreements(Facts.plain_rows()) == [] : List<String>}

# Fail closed: before the human chooses, no approval is admitted, and no plain approval is taken.
law unchosen_admits_nothing:
  for approval: Signing.Approval
  {Signing.admits(Signing.HolderNone{}, approval) == False{} : Bool}

law unchosen_takes_no_plain_approval:
  {Signing.plain_accepted(Signing.HolderNone{}) == False{} : Bool}

# With a signer set, an approval nobody signed is not admitted, and the plain approval is refused.
law signer_admits_nothing_unsigned:
  {Signing.admits(Signing.HolderSet{}, Signing.AdmitUnsigned{}) == False{} : Bool}

law signer_takes_no_plain_approval:
  {Signing.plain_accepted(Signing.HolderSet{}) == False{} : Bool}

# An approval of one action never admits or spends another.
law bindings_cover_domain:
  {Signing.bind_inputs(Facts.bind_rows()) == Signing.bind_domain() : List<String>}

law approvals_are_bound_to_their_action:
  {Signing.bind_disagreements(Facts.bind_rows()) == [] : List<String>}
