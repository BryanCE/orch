# The Rust verifier answers what Consent.bend's `verify` answers, the refusal included, on every
# probe in Verifier.bend: so every consent law proven of the model holds of the code.
import Base
import ./Verifier.bend as Verifier
import ./VerifierFacts.bend as Facts

law verifier_covers_domain:
  {Verifier.inputs(Facts.verifier_rows()) == Verifier.domain() : List<String>}

law verifier_matches_model:
  {Verifier.disagreements(Facts.verifier_rows()) == [] : List<String>}
