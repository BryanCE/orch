//! garm's grant system: requests for actions, the human's approvals and denials, spends, and
//! how the human chose to approve. The state is a fold of the history: every event passes
//! `State::step`, live before it is written and again each time the history is read, so a history
//! that breaks a rule is refused whole.
//!
//! How the human approves is one of three: not chosen, which approves nothing; off, by the human's
//! choice, where a plain approval stands; or a signer, whose signature alone approves. Once a
//! signer is set, changing it or turning signing off spends an approval that signer signed.

use std::collections::{BTreeMap, HashMap, HashSet};

use serde::{Deserialize, Serialize};

use crate::config::SignerKind;
use crate::consent::{verify, Challenge, Digest, KeyMatch, Nonce, Refusal, Verdict};
use crate::keys::{action_digest, canonical_action, present, EnrolledKey};

pub type RequestId = String;
/// Milliseconds since the Unix epoch.
pub type Millis = u64;

/// One exact action a client asks the human to approve: a kind and its params, as the client
/// names them. garm reads neither; the human's signature covers their canonical bytes.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct Action {
    pub kind: String,
    pub params: BTreeMap<String, String>,
}

impl Action {
    pub fn digest(&self) -> Digest {
        action_digest(canonical_action(&self.kind, &self.params).as_bytes())
    }
}

/// The kind of action that changes how grants are approved, with `to` naming the new choice.
pub const SIGNING_KIND: &str = "garm.signing";

/// The action a change of signing to `to` spends.
pub fn signing_action(to: Choice) -> Action {
    Action { kind: SIGNING_KIND.into(), params: BTreeMap::from([("to".to_owned(), to.name().to_owned())]) }
}

/// What the human can choose: off, or one signer.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum Choice {
    Off,
    Tpm,
    Pin,
    Hello,
}

impl Choice {
    pub fn name(self) -> &'static str {
        self.signer().map_or("off", SignerKind::name)
    }

    pub fn parse(name: &str) -> Option<Choice> {
        if name == "off" { Some(Choice::Off) } else { SignerKind::parse(name).map(Choice::from) }
    }

    /// The signer this choice names; none for off.
    pub fn signer(self) -> Option<SignerKind> {
        match self {
            Choice::Off => None,
            Choice::Tpm => Some(SignerKind::Tpm),
            Choice::Pin => Some(SignerKind::Pin),
            Choice::Hello => Some(SignerKind::Hello),
        }
    }
}

impl From<SignerKind> for Choice {
    fn from(kind: SignerKind) -> Self {
        match kind {
            SignerKind::Tpm => Choice::Tpm,
            SignerKind::Pin => Choice::Pin,
            SignerKind::Hello => Choice::Hello,
        }
    }
}

/// A signer the human set: its kind, the name its key lives under, and the key's public half.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct Keyed {
    pub signer: SignerKind,
    pub key_name: String,
    pub key: EnrolledKey,
}

/// How the human chose to approve grants.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "state", rename_all = "kebab-case")]
pub enum Signing {
    Off,
    Signer(Keyed),
}

impl Signing {
    pub fn choice(&self) -> Choice {
        match self {
            Signing::Off => Choice::Off,
            Signing::Signer(keyed) => match keyed.signer {
                SignerKind::Tpm => Choice::Tpm,
                SignerKind::Pin => Choice::Pin,
                SignerKind::Hello => Choice::Hello,
            },
        }
    }
}

/// The human's signature on an approval: the challenge nonce it answered, and the signature.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct Proof {
    #[serde(with = "hex")]
    pub nonce: Nonce,
    #[serde(with = "hex")]
    pub signature: Vec<u8>,
}

/// One line of the history. `at` is when it happened.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "event", rename_all = "kebab-case")]
pub enum Event {
    /// The human chose how grants are approved.
    Signing { signing: Signing, at: Millis },
    /// A client asked for `action`, on behalf of `by` when it names one.
    Request { id: RequestId, action: Action, by: Option<String>, at: Millis },
    /// garm issued a challenge for a pending request, for the human's signer to sign.
    Challenge {
        id: RequestId,
        #[serde(with = "hex")]
        nonce: Nonce,
        expires: Millis,
        at: Millis,
    },
    /// The human approved a request until `expires`: plainly with signing off, signed with a signer.
    Approve { id: RequestId, expires: Millis, proof: Option<Proof>, at: Millis },
    Deny { id: RequestId, at: Millis },
    /// An approval was used, once, on behalf of `by` when it names one.
    Spend { id: RequestId, by: Option<String>, at: Millis },
}

/// Where a request stands.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Decision {
    Pending,
    Approved { expires: Millis, proof: Option<Proof> },
    Denied,
    Spent,
}

/// A request and where it stands.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Entry {
    pub id: RequestId,
    pub action: Action,
    pub digest: Digest,
    pub by: Option<String>,
    pub at: Millis,
    pub decision: Decision,
}

/// Why an event is refused.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Refused {
    /// No request has this id.
    Unknown(RequestId),
    /// A request with this id, or a challenge with this nonce, exists already.
    Duplicate,
    /// The request is no longer pending: a request is decided once.
    Decided(RequestId),
    /// The human has not chosen how grants are approved, so none is.
    NotChosen,
    /// A signer is set, so only its signature approves.
    SignatureRequired,
    /// Signing is off, so there is no signer to challenge or sign.
    SigningOff,
    /// The signature is not the human's consent to this request.
    Consent(Refusal),
    /// No unexpired approval passes for this request.
    NotApproved(RequestId),
    /// A signer is set: changing how grants are approved spends an approval it signed first.
    SigningLocked,
}

impl Refused {
    /// The refusal's name on the protocol.
    pub fn code(&self) -> &'static str {
        match self {
            Refused::Unknown(_) => "unknown",
            Refused::Duplicate => "duplicate",
            Refused::Decided(_) => "decided",
            Refused::NotChosen => "not-chosen",
            Refused::SignatureRequired => "signature-required",
            Refused::SigningOff => "signing-off",
            Refused::Consent(_) => "consent",
            Refused::NotApproved(_) => "not-approved",
            Refused::SigningLocked => "signing-locked",
        }
    }
}

impl std::fmt::Display for Refused {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Refused::Unknown(id) => write!(f, "no request {id}"),
            Refused::Duplicate => write!(f, "that id or nonce exists already"),
            Refused::Decided(id) => write!(f, "request {id} is not pending: a request is decided once"),
            Refused::NotChosen => write!(f, "no way of approving grants is chosen, so none is approved"),
            Refused::SignatureRequired => write!(f, "a signer is set, so only its signature approves"),
            Refused::SigningOff => write!(f, "signing is off, so there is no signer"),
            Refused::Consent(why) => write!(f, "the signature is not your consent: {}", refusal_text(*why)),
            Refused::NotApproved(id) => write!(f, "request {id} has no approval that passes"),
            Refused::SigningLocked => write!(f, "a signer is set: changing it takes an approval it signed"),
        }
    }
}

impl std::error::Error for Refused {}

fn refusal_text(why: Refusal) -> &'static str {
    match why {
        Refusal::Unissued => "garm issued no such challenge for this request",
        Refusal::Replay => "that challenge was answered already",
        Refusal::Expired => "the challenge expired",
        Refusal::OtherAction => "it covers another action",
        Refusal::OtherKey => "it was not made with your key",
        Refusal::Unverified => "the signer did not verify you",
    }
}

/// Everything the history says: how the human approves, and every request.
#[derive(Clone, Debug, Default)]
pub struct State {
    signing: Option<Signing>,
    requests: BTreeMap<RequestId, Entry>,
    challenges: HashMap<Nonce, (RequestId, Challenge)>,
    answered: HashSet<Nonce>,
    /// The action the event just before spent, so a change of signing follows the spend of its
    /// approval directly.
    just_spent: Option<Action>,
}

impl State {
    /// How the human chose to approve grants; none until they choose.
    pub fn signing(&self) -> Option<&Signing> {
        self.signing.as_ref()
    }

    pub fn entry(&self, id: &str) -> Option<&Entry> {
        self.requests.get(id)
    }

    /// Every pending request, newest first.
    pub fn pending(&self) -> Vec<&Entry> {
        let mut pending: Vec<&Entry> = self.requests.values().filter(|entry| entry.decision == Decision::Pending).collect();
        pending.sort_by(|a, b| b.at.cmp(&a.at).then_with(|| a.id.cmp(&b.id)));
        pending
    }

    /// The pending request for exactly this action, if one waits.
    pub fn pending_for(&self, action: &Action) -> Option<&Entry> {
        let digest = action.digest();
        self.pending().into_iter().find(|entry| entry.digest == digest)
    }

    /// The newest approval of exactly this action that is unexpired at `now`, unspent, and passes
    /// the proof the current signing asks.
    pub fn admissible(&self, action: &Action, now: Millis) -> Option<&Entry> {
        let digest = action.digest();
        self.requests
            .values()
            .filter(|entry| entry.digest == digest && self.passes(entry, now))
            .max_by(|a, b| a.at.cmp(&b.at).then_with(|| a.id.cmp(&b.id)))
    }

    /// Whether `entry` is an approval unexpired at `now` that proves the human approved it. Not
    /// chosen proves nothing; off takes the plain approval; a signer takes its signature, checked
    /// again against the signer set now.
    fn passes(&self, entry: &Entry, now: Millis) -> bool {
        let Decision::Approved { expires, proof } = &entry.decision else { return false };
        if now >= *expires {
            return false;
        }
        match (&self.signing, proof) {
            (None, _) => false,
            (Some(Signing::Off), _) => true,
            (Some(Signing::Signer(_)), None) => false,
            (Some(Signing::Signer(keyed)), Some(proof)) => signed_by(keyed, proof, entry.digest),
        }
    }

    /// Apply one event when the rules allow it. A refused event changes nothing.
    pub fn step(&mut self, event: &Event) -> Result<(), Refused> {
        let just_spent = self.just_spent.take();
        let result = self.apply(event, just_spent.as_ref());
        if result.is_err() {
            self.just_spent = just_spent;
        }
        result
    }

    fn apply(&mut self, event: &Event, just_spent: Option<&Action>) -> Result<(), Refused> {
        match event {
            Event::Signing { signing, .. } => {
                if matches!(self.signing, Some(Signing::Signer(_))) && just_spent != Some(&signing_action(signing.choice())) {
                    return Err(Refused::SigningLocked);
                }
                self.signing = Some(signing.clone());
            }
            Event::Request { id, action, by, at } => {
                if self.requests.contains_key(id) {
                    return Err(Refused::Duplicate);
                }
                let entry = Entry { id: id.clone(), action: action.clone(), digest: action.digest(), by: by.clone(), at: *at, decision: Decision::Pending };
                self.requests.insert(id.clone(), entry);
            }
            Event::Challenge { id, nonce, expires, .. } => {
                let digest = self.pending_entry(id)?.digest;
                self.signer()?;
                if self.challenges.contains_key(nonce) {
                    return Err(Refused::Duplicate);
                }
                self.challenges.insert(*nonce, (id.clone(), Challenge { nonce: *nonce, digest, expires: *expires }));
            }
            Event::Approve { id, expires, proof, at } => {
                let digest = self.pending_entry(id)?.digest;
                match (&self.signing, proof) {
                    (None, _) => return Err(Refused::NotChosen),
                    (Some(Signing::Off), None) => {}
                    (Some(Signing::Off), Some(_)) => return Err(Refused::SigningOff),
                    (Some(Signing::Signer(_)), None) => return Err(Refused::SignatureRequired),
                    (Some(Signing::Signer(keyed)), Some(proof)) => {
                        self.consent(keyed, id, digest, proof, *at)?;
                        self.answered.insert(proof.nonce);
                    }
                }
                self.set_decision(id, Decision::Approved { expires: *expires, proof: proof.clone() });
            }
            Event::Deny { id, .. } => {
                self.pending_entry(id)?;
                self.set_decision(id, Decision::Denied);
            }
            Event::Spend { id, at, .. } => {
                let entry = self.requests.get(id).ok_or_else(|| Refused::Unknown(id.clone()))?;
                if !self.passes(entry, *at) {
                    return Err(Refused::NotApproved(id.clone()));
                }
                let action = entry.action.clone();
                self.set_decision(id, Decision::Spent);
                self.just_spent = Some(action);
            }
        }
        Ok(())
    }

    fn pending_entry(&self, id: &str) -> Result<&Entry, Refused> {
        let entry = self.requests.get(id).ok_or_else(|| Refused::Unknown(id.to_owned()))?;
        if entry.decision != Decision::Pending {
            return Err(Refused::Decided(id.to_owned()));
        }
        Ok(entry)
    }

    /// The signer set now.
    pub fn signer(&self) -> Result<&Keyed, Refused> {
        match &self.signing {
            None => Err(Refused::NotChosen),
            Some(Signing::Off) => Err(Refused::SigningOff),
            Some(Signing::Signer(keyed)) => Ok(keyed),
        }
    }

    /// Whether `proof` is the human's consent to request `id`, against the challenge garm
    /// issued for it, as laws/Consent.bend's `verify` judges.
    fn consent(&self, keyed: &Keyed, id: &str, digest: Digest, proof: &Proof, at: Millis) -> Result<(), Refused> {
        let challenge = match self.challenges.get(&proof.nonce) {
            Some((issued_for, challenge)) if issued_for == id => challenge,
            _ => return Err(Refused::Consent(Refusal::Unissued)),
        };
        let presented = present(std::slice::from_ref(&keyed.key), proof.nonce, digest, &proof.signature).map_err(|_| Refused::Consent(Refusal::OtherKey))?;
        match verify(challenge, &presented, &self.answered, at) {
            Verdict::Consented(_) => Ok(()),
            Verdict::Refused(why) => Err(Refused::Consent(why)),
        }
    }

    fn set_decision(&mut self, id: &str, decision: Decision) {
        if let Some(entry) = self.requests.get_mut(id) {
            entry.decision = decision;
        }
    }
}

/// Whether `proof` is a signature by `keyed`'s key, with the user verified, over this action.
fn signed_by(keyed: &Keyed, proof: &Proof, digest: Digest) -> bool {
    matches!(
        present(std::slice::from_ref(&keyed.key), proof.nonce, digest, &proof.signature),
        Ok(presented) if presented.key == KeyMatch::Human && presented.verified
    )
}

/// Characters in a request id: unambiguous to read aloud and to retype.
const ID_ALPHABET: &[u8] = b"0123456789abcdefghijklmnopqrstuvwxyz";
const ID_LENGTH: usize = 8;

/// A fresh request id.
pub fn mint_id() -> Result<RequestId, getrandom::Error> {
    let mut bytes = [0u8; ID_LENGTH];
    getrandom::fill(&mut bytes)?;
    Ok(bytes.iter().map(|byte| char::from(ID_ALPHABET[usize::from(*byte) % ID_ALPHABET.len()])).collect())
}

/// A fresh challenge nonce.
pub fn mint_nonce() -> Result<Nonce, getrandom::Error> {
    let mut nonce: Nonce = [0; 32];
    getrandom::fill(&mut nonce)?;
    Ok(nonce)
}
