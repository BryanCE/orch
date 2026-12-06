//! orch-guard's protocol: one JSON call in, one JSON answer out. Any program can be a client;
//! orch is the first. Approving is never only a call: a signer's approval carries the human's
//! signature, made at the PIN prompt `orch-guard sign` shows.

use serde::{Deserialize, Serialize};

use crate::config::SignerKind;

use crate::consent::Nonce;
use crate::grants::{mint_id, mint_nonce, signing_action, Action, Choice, Entry, Event, Keyed, Millis, Proof, Refused, RequestId, Signing};
use crate::history::{History, HistoryError};
use crate::keys::EnrolledKey;

#[derive(Debug, Deserialize)]
#[serde(tag = "op", rename_all = "kebab-case")]
pub enum Call {
    State,
    Pending,
    Request { action: Action, by: Option<String>, reuse: bool },
    Approve { id: RequestId, ttl_ms: Millis },
    Deny { id: RequestId },
    Challenge { id: RequestId, ttl_ms: Millis },
    ApproveSigned { id: RequestId, #[serde(with = "hex")] nonce: Nonce, #[serde(with = "hex")] signature: Vec<u8>, ttl_ms: Millis },
    Admit { action: Action },
    Spend { action: Action, by: Option<String> },
    SetSigning { to: Choice, key_name: String, key: Option<EnrolledKey> },
}

#[derive(Debug)]
pub enum CallFailure { Refused(Refused), History(HistoryError), Random(getrandom::Error) }

impl From<HistoryError> for CallFailure {
    fn from(error: HistoryError) -> Self {
        match error { HistoryError::Refused(reason) => Self::Refused(reason), other => Self::History(other) }
    }
}
impl From<getrandom::Error> for CallFailure {
    fn from(error: getrandom::Error) -> Self { Self::Random(error) }
}

/// A request as a client reads it.
#[derive(Debug, Serialize)]
pub struct RequestView { pub id: RequestId, pub action: Action, pub by: Option<String>, pub at: Millis }

#[derive(Debug, Serialize)]
pub struct SignerView { pub signer: SignerKind, pub key_name: String }

/// What a call answers.
#[derive(Debug, Serialize)]
#[serde(untagged)]
pub enum Answer {
    State { signing: Option<Signing> },
    Pending { requests: Vec<RequestView> },
    Asked { request: RequestView, new: bool },
    Decided { id: RequestId, expires: Millis },
    Denied { id: RequestId },
    Challenged { id: RequestId, #[serde(with = "hex")] nonce: Nonce, action: Action, expires: Millis, signer: SignerView },
    Admitted { granted: bool },
    Spent { spent: bool, #[serde(skip_serializing_if = "Option::is_none")] id: Option<RequestId> },
    Signing(SigningStep),
}

/// One step of `set-signing`.
#[derive(Debug, Serialize)]
#[serde(tag = "state", rename_all = "kebab-case")]
pub enum SigningStep { NeedsApproval { id: RequestId }, Ready { key_name: String }, Set { signing: Signing } }

impl From<&Entry> for RequestView {
    fn from(entry: &Entry) -> Self { Self { id: entry.id.clone(), action: entry.action.clone(), by: entry.by.clone(), at: entry.at } }
}

fn ask(history: &mut History, action: Action, by: Option<String>, reuse: bool, now: Millis) -> Result<(RequestView, bool), CallFailure> {
    if reuse && let Some(entry) = history.state().pending_for(&action) { return Ok((RequestView::from(entry), false)); }
    let id = mint_id()?;
    history.record(Event::Request { id: id.clone(), action, by, at: now })?;
    let entry = history.state().entry(&id).ok_or_else(|| CallFailure::Refused(Refused::Unknown(id.clone())))?;
    Ok((RequestView::from(entry), true))
}

pub fn answer(history: &mut History, call: Call, now: Millis) -> Result<Answer, CallFailure> {
    match call {
        Call::State => Ok(Answer::State { signing: history.state().signing().cloned() }),
        Call::Pending => Ok(Answer::Pending { requests: history.state().pending().into_iter().map(RequestView::from).collect() }),
        Call::Request { action, by, reuse } => { let (request, new) = ask(history, action, by, reuse, now)?; Ok(Answer::Asked { request, new }) },
        Call::Approve { id, ttl_ms } => {
            let expires = now.saturating_add(ttl_ms);
            history.record(Event::Approve { id: id.clone(), expires, proof: None, at: now })?;
            Ok(Answer::Decided { id, expires })
        }
        Call::Deny { id } => { history.record(Event::Deny { id: id.clone(), at: now })?; Ok(Answer::Denied { id }) }
        Call::Challenge { id, ttl_ms } => {
            let nonce = mint_nonce()?;
            let expires = now.saturating_add(ttl_ms);
            history.record(Event::Challenge { id: id.clone(), nonce, expires, at: now })?;
            let keyed = history.state().signer().map_err(CallFailure::Refused)?;
            let entry = history.state().entry(&id).ok_or_else(|| CallFailure::Refused(Refused::Unknown(id.clone())))?;
            Ok(Answer::Challenged { id, nonce, action: entry.action.clone(), expires, signer: SignerView { signer: keyed.signer, key_name: keyed.key_name.clone() } })
        }
        Call::ApproveSigned { id, nonce, signature, ttl_ms } => {
            let expires = now.saturating_add(ttl_ms);
            history.record(Event::Approve { id: id.clone(), expires, proof: Some(Proof { nonce, signature }), at: now })?;
            Ok(Answer::Decided { id, expires })
        }
        Call::Admit { action } => Ok(Answer::Admitted { granted: history.state().admissible(&action, now).is_some() }),
        Call::Spend { action, by } => {
            if let Some(entry) = history.state().admissible(&action, now) {
                let id = entry.id.clone();
                history.record(Event::Spend { id: id.clone(), by, at: now })?;
                Ok(Answer::Spent { spent: true, id: Some(id) })
            } else { Ok(Answer::Spent { spent: false, id: None }) }
        }
        Call::SetSigning { to, key_name, key } => {
            let locked = history.state().signer().is_ok();
            let change = signing_action(to);
            if locked && history.state().admissible(&change, now).is_none() {
                let asked = ask(history, change, None, true, now)?;
                return Ok(Answer::Signing(SigningStep::NeedsApproval { id: asked.0.id }));
            }
            let signing = match (to.signer(), key) {
                (None, _) => Signing::Off,
                (Some(signer), Some(key)) => Signing::Signer(Keyed { signer, key_name, key }),
                (Some(_), None) => return Ok(Answer::Signing(SigningStep::Ready { key_name })),
            };
            if locked {
                let id = history.state().admissible(&change, now).map(|entry| entry.id.clone()).ok_or(CallFailure::Refused(Refused::NotApproved("guard.signing".into())))?;
                history.record(Event::Spend { id, by: None, at: now })?;
            }
            history.record(Event::Signing { signing: signing.clone(), at: now })?;
            Ok(Answer::Signing(SigningStep::Set { signing }))
        }
    }
}
