# orch-guard's laws. Consent.bend is the model of orch-guard and ConsentLaws.bend its spec, proven
# in ConsentProof.bend. VerifierLaws.bend holds the Rust verifier to the model, over the facts
# examples/facts.rs writes to VerifierFacts.bend. `bun run laws:guard` checks them all.
import Base
import ./ConsentProof.bend as ConsentProof
import ./VerifierProof.bend as VerifierProof
