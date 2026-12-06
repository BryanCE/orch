//! The challenges orch-guard issued and the nonces consents have spent. A consent spends its nonce
//! the moment it is accepted, so the same signature presented again is a replay
//! (ConsentLaws.bend `consent_is_single_use`).

use std::collections::{HashMap, HashSet};

use crate::consent::{verify, Challenge, Digest, Nonce, Presented, Refusal, Verdict};

#[derive(Debug)]
pub enum IssueError {
    Random(getrandom::Error),
}

impl std::fmt::Display for IssueError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            IssueError::Random(e) => write!(f, "no random nonce: {e}"),
        }
    }
}

impl std::error::Error for IssueError {}

#[derive(Default)]
pub struct Ledger {
    issued: HashMap<Nonce, Challenge>,
    spent: HashSet<Nonce>,
}

impl Ledger {
    /// Issue a challenge for the action with this digest, good for `ttl` ms from `now`.
    pub fn issue(&mut self, digest: Digest, now: u64, ttl: u64) -> Result<Challenge, IssueError> {
        let mut nonce: Nonce = [0; 32];
        getrandom::fill(&mut nonce).map_err(IssueError::Random)?;
        let challenge = Challenge { nonce, digest, expires: now.saturating_add(ttl) };
        self.issued.insert(nonce, challenge.clone());
        Ok(challenge)
    }

    /// The verdict on `presented`; a consent spends its nonce.
    pub fn consume(&mut self, presented: &Presented, now: u64) -> Verdict {
        let Some(challenge) = self.issued.get(&presented.nonce) else {
            return Verdict::Refused(Refusal::Unissued);
        };
        let verdict = verify(challenge, presented, &self.spent, now);
        if verdict.is_consent() {
            self.spent.insert(presented.nonce);
        }
        verdict
    }
}
