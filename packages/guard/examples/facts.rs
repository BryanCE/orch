//! Writes laws/VerifierFacts.bend: the verdict `consent::verify` gives every probe of
//! laws/Verifier.bend, in the order its `domain()` walks them. Run by `bun run laws:guard`.

use std::collections::HashSet;
use std::path::Path;

use orch_guard::consent::{verify, Challenge, KeyMatch, Presented, Refusal, Verdict};

/// A model number as 32 bytes: nonces and digests are numbers in the model, bytes here.
fn bytes(n: u8) -> [u8; 32] {
    [n; 32]
}

/// The model number a 32-byte value stands for. Every probe value is one byte repeated.
fn number(value: &[u8; 32]) -> u8 {
    assert!(value.iter().all(|b| *b == value[0]), "a probe value is one byte repeated");
    value[0]
}

fn bool_term(b: bool) -> &'static str {
    if b { "True{}" } else { "False{}" }
}

fn verdict_term(verdict: &Verdict) -> String {
    match verdict {
        Verdict::Consented(digest) => format!("C.Consented{{{}n}}", number(digest)),
        Verdict::Refused(why) => {
            let name = match why {
                Refusal::Unissued => "RefuseUnissued",
                Refusal::Replay => "RefuseReplay",
                Refusal::Expired => "RefuseExpired",
                Refusal::OtherAction => "RefuseOtherAction",
                Refusal::OtherKey => "RefuseOtherKey",
                Refusal::Unverified => "RefuseUnverified",
            };
            format!("C.Refused{{C.{name}{{}}}}")
        }
    }
}

/// The spent nonces each case of Verifier.bend's `spent_case` names.
fn spent_case(case: u8) -> HashSet<[u8; 32]> {
    match case {
        0 => HashSet::new(),
        1 => HashSet::from([bytes(5)]),
        _ => HashSet::from([bytes(6)]),
    }
}

fn main() {
    let challenge = Challenge { nonce: bytes(5), digest: bytes(1), expires: 10 };
    let keys = [(KeyMatch::Human, "C.HumanKey{}"), (KeyMatch::Other, "C.OtherKey{7n}")];
    let mut rows = Vec::new();
    for (key, key_term) in keys {
        for nonce in [5u8, 6] {
            for digest in [1u8, 2] {
                for verified in [true, false] {
                    for case in [0u8, 1, 2] {
                        for now in [9u64, 10] {
                            let presented = Presented { key, nonce: bytes(nonce), digest: bytes(digest), verified };
                            let verdict = verify(&challenge, &presented, &spent_case(case), now);
                            rows.push(format!(
                                "    Verifier.VerifierRow{{C.Signature{{{key_term}, {nonce}n, {digest}n, {}}}, {case}n, {now}n, {}}}",
                                bool_term(verified),
                                verdict_term(&verdict),
                            ));
                        }
                    }
                }
            }
        }
    }
    let text = format!(
        "# Written by examples/facts.rs from the code. Never edit it: it is written again every run.\n\
         import Base\n\
         import ./Consent.bend as C\n\
         import ./Verifier.bend as Verifier\n\
         \n\
         # Every probe, and the verdict orch-guard's verifier gave it.\n\
         def verifier_rows() -> List<Verifier.VerifierRow>:\n  [\n{}\n  ]\n",
        rows.join(",\n"),
    );
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("laws/VerifierFacts.bend");
    std::fs::write(&path, text).unwrap_or_else(|e| panic!("cannot write {}: {e}", path.display()));
}
