# The proofs of SignerLaws.bend.
import Base
import ./Signer.bend as Signer
import ./SignerLaws.bend as Laws

def Laws.signer_steps_cover_domain():
  {==}

def Laws.signer_steps_match_model():
  {==}

def Laws.signer_needs_the_operator(holder, approval, change):
  {==}

def Laws.set_signer_needs_its_signature(approval, change):
  match approval change:
    case Signer.SignerApprovalNone{} _:
      {==}
    case Signer.SignerApprovalUnsigned{} _:
      {==}

def Laws.admissions_cover_domain():
  {==}

def Laws.admissions_match_model():
  {==}

def Laws.plain_approvals_cover_domain():
  {==}

def Laws.plain_approvals_match_model():
  {==}

def Laws.unchosen_admits_nothing(approval):
  {==}

def Laws.unchosen_takes_no_plain_approval():
  {==}

def Laws.signer_admits_nothing_unsigned(approval):
  {==}

def Laws.signer_takes_no_plain_approval():
  {==}
