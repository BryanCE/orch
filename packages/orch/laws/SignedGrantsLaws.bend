# The laws of orchd's grant decision: grantAllowed decides as Consent.bend's decide_grant does, so
# the grant laws proven of the model (never by an agent, never by nobody, never without consent to
# this exact action) hold of orchd.
import Base
import ./SignedGrants.bend as SignedGrants
import ./SignedGrantsFacts.bend as Facts

law signed_grants_cover_domain:
  {SignedGrants.inputs(Facts.signed_grant_rows()) == SignedGrants.domain() : List<String>}

law signed_grants_match_model:
  {SignedGrants.disagreements(Facts.signed_grant_rows()) == [] : List<String>}
