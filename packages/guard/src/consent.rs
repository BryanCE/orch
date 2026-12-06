//! The verdict on one signature, as laws/Consent.bend's `verify` gives it. Every check here is one
//! of the model's, in the model's order: issued, fresh, live, the action, the key, verification.
//! laws/VerifierLaws.bend holds this code to the model; change both or neither.

use std::collections::HashSet;

/// A challenge nonce: random, made by orch-guard, never chosen by a caller.
pub type Nonce = [u8; 32];
/// The SHA-256 of one exact action.
pub type Digest = [u8; 32];

/// A challenge orch-guard issued for one action, and the time (ms) it stops being good.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Challenge {
    pub nonce: Nonce,
    pub digest: Digest,
    pub expires: u64,
}

/// Which key a signature is valid under: the human's enrolled key, or no enrolled key.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum KeyMatch {
    Human,
    Other,
}

/// A signature, decoded at the crypto boundary: the key it is valid under, the nonce and action it
/// covers, and whether the hardware verified the user rather than only sensing presence.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Presented {
    pub key: KeyMatch,
    pub nonce: Nonce,
    pub digest: Digest,
    pub verified: bool,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Refusal {
    Unissued,
    Replay,
    Expired,
    OtherAction,
    OtherKey,
    Unverified,
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Verdict {
    Consented(Digest),
    Refused(Refusal),
}

impl Verdict {
    pub fn is_consent(&self) -> bool {
        matches!(self, Verdict::Consented(_))
    }
}

/// orch-guard's verdict on `presented`, against the challenge it issued under that nonce, the
/// nonces already spent, and the time now (ms).
pub fn verify(challenge: &Challenge, presented: &Presented, spent: &HashSet<Nonce>, now: u64) -> Verdict {
    let refusal = if challenge.nonce != presented.nonce {
        Refusal::Unissued
    } else if spent.contains(&presented.nonce) {
        Refusal::Replay
    } else if now >= challenge.expires {
        Refusal::Expired
    } else if presented.digest != challenge.digest {
        Refusal::OtherAction
    } else if presented.key != KeyMatch::Human {
        Refusal::OtherKey
    } else if !presented.verified {
        Refusal::Unverified
    } else {
        return Verdict::Consented(challenge.digest);
    };
    Verdict::Refused(refusal)
}
