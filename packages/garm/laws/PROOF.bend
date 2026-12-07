# garm's laws. Consent.bend is the model of garm and ConsentLaws.bend its spec, proven
# in ConsentProof.bend. VerifierLaws.bend holds the Rust verifier to the model, over the facts
# examples/facts.rs writes to VerifierFacts.bend. GrantsLaws.bend and SigningLaws.bend hold the
# grant system (src/grants.rs, through src/call.rs) to Grants.bend and Signing.bend, over the facts
# examples/grant_facts.rs writes, and RollbackLaws.bend holds the history (src/history.rs) to
# Rollback.bend against a history cut short or copied back. `bun run laws:garm` checks them all.
import Base
import ./ConsentProof.bend as ConsentProof
import ./VerifierProof.bend as VerifierProof
import ./GrantsProof.bend as GrantsProof
import ./SigningProof.bend as SigningProof
import ./RollbackProof.bend as RollbackProof
