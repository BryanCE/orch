//! What a person and a tool do with garm: choose how grants are
//! approved, see what waits, approve or deny it, test the signer, and gate an action. Every step is
//! a call on the history (src/call.rs), so every client, by command line or by JSON, keeps one
//! set of rules. Who the person is comes in as a `Human`: the signer that proves them, and the terminal
//! that asks them.

use std::collections::BTreeMap;
use std::io::{BufRead, BufReader, Write};

use crate::call::{answer, Answer, Call, CallFailure, RequestView, SigningStep};
use crate::config::SignerKind;
use crate::grants::{mint_nonce, Action, Choice, Millis, Refused, RequestId, Signing};
use crate::history::History;
use crate::keys::message;
use crate::signer::{Signer, SignerError};

/// The person at the terminal: the signer that proves them, and the prompt that asks them.
pub trait Human {
    /// The signer of `kind` holding the key named `key_name`.
    fn signer(&self, kind: SignerKind, key_name: &str) -> Result<Box<dyn Signer>, SignerError>;
    /// Show `action`, exactly as an approval covers it, before it is approved.
    fn show(&self, action: &Action);
    /// Ask whether to approve the action just shown, with signing off: the person's answer is
    /// the approval.
    fn confirm(&self) -> Result<bool, String>;
}

/// How long an approval lasts once given, and how long a challenge waits to be signed.
#[derive(Clone, Copy, Debug)]
pub struct Ttl {
    pub approval_ms: Millis,
    pub challenge_ms: Millis,
}

#[derive(Debug)]
pub enum HumanError {
    /// garm's rules refused the step.
    Refused(Refused),
    /// The signer could not prove the person, or they did not sign.
    Signer(SignerError),
    /// The person answered no.
    Declined,
    Failed(String),
}

impl From<CallFailure> for HumanError {
    fn from(failure: CallFailure) -> Self {
        match failure {
            CallFailure::Refused(why) => HumanError::Refused(why),
            CallFailure::History(e) => HumanError::Failed(e.to_string()),
            CallFailure::Random(e) => HumanError::Failed(e.to_string()),
        }
    }
}

impl From<SignerError> for HumanError {
    fn from(e: SignerError) -> Self {
        HumanError::Signer(e)
    }
}

impl std::fmt::Display for HumanError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            HumanError::Refused(why) => write!(f, "{why}"),
            HumanError::Signer(e) => write!(f, "{e}"),
            HumanError::Declined => write!(f, "not approved: you answered no"),
            HumanError::Failed(e) => write!(f, "{e}"),
        }
    }
}

fn unexpected(answer: &Answer) -> HumanError {
    HumanError::Failed(format!("garm answered out of turn: {answer:?}"))
}

/// The action as a person reads it: the kind, then each parameter.
pub fn describe(action: &Action) -> String {
    let mut text = format!("    {}\n", action.kind);
    for (name, value) in &action.params {
        text.push_str(&format!("      {name}: {value}\n"));
    }
    text
}

/// What waits for the person.
pub fn pending(history: &mut History, now: Millis) -> Result<Vec<RequestView>, HumanError> {
    match answer(history, Call::Pending, now)? {
        Answer::Pending { requests } => Ok(requests),
        other => Err(unexpected(&other)),
    }
}

/// How the person approves grants now: not chosen, off, or a signer.
pub fn signing(history: &History) -> Option<Signing> {
    history.state().signing().cloned()
}

/// Approve request `id`. With a signer set the signer signs a fresh challenge over the action;
/// with signing off the person's answer at the terminal is the approval.
pub fn approve(history: &mut History, human: &dyn Human, id: &str, ttl: Ttl, now: Millis) -> Result<Millis, HumanError> {
    match history.state().signing() {
        None => Err(HumanError::Refused(Refused::NotChosen)),
        Some(Signing::Off) => {
            let action = history.state().entry(id).ok_or_else(|| HumanError::Refused(Refused::Unknown(id.to_owned())))?.action.clone();
            human.show(&action);
            if !human.confirm().map_err(HumanError::Failed)? {
                return Err(HumanError::Declined);
            }
            decided(answer(history, Call::Approve { id: id.to_owned(), ttl_ms: ttl.approval_ms }, now)?)
        }
        Some(Signing::Signer(_)) => {
            let (nonce, action, signer) = match answer(history, Call::Challenge { id: id.to_owned(), ttl_ms: ttl.challenge_ms }, now)? {
                Answer::Challenged { nonce, action, signer, .. } => (nonce, action, signer),
                other => return Err(unexpected(&other)),
            };
            human.show(&action);
            let signature = human.signer(signer.signer, &signer.key_name)?.sign(&message(&nonce, &action.digest()))?;
            decided(answer(history, Call::ApproveSigned { id: id.to_owned(), nonce, signature, ttl_ms: ttl.approval_ms }, now)?)
        }
    }
}

fn decided(answer: Answer) -> Result<Millis, HumanError> {
    match answer {
        Answer::Decided { expires, .. } => Ok(expires),
        other => Err(unexpected(&other)),
    }
}

pub fn deny(history: &mut History, id: &str, now: Millis) -> Result<(), HumanError> {
    answer(history, Call::Deny { id: id.to_owned() }, now)?;
    Ok(())
}

/// Choose how grants are approved. A set signer first signs its own approval of the change; a
/// new signer then enrolls its key, which garm keeps as the one whose signature counts.
pub fn choose(history: &mut History, human: &dyn Human, to: Choice, key_name: &str, ttl: Ttl, now: Millis) -> Result<Signing, HumanError> {
    let mut approved = false;
    loop {
        match answer(history, Call::SetSigning { to, key_name: key_name.to_owned(), key: None }, now)? {
            Answer::Signing(SigningStep::Set { signing }) => return Ok(signing),
            Answer::Signing(SigningStep::NeedsApproval { id }) if !approved => {
                approve(history, human, &id, ttl, now)?;
                approved = true;
            }
            Answer::Signing(SigningStep::Ready { key_name }) => {
                let kind = to.signer().ok_or_else(|| HumanError::Failed("off has no key to enroll".into()))?;
                let key = human.signer(kind, &key_name)?.enroll()?;
                return match answer(history, Call::SetSigning { to, key_name, key: Some(key) }, now)? {
                    Answer::Signing(SigningStep::Set { signing }) => Ok(signing),
                    other => Err(unexpected(&other)),
                };
            }
            other => return Err(unexpected(&other)),
        }
    }
}

/// The action `test` signs: it names nothing, and approving it lets nothing through.
pub const TEST_KIND: &str = "garm.test";

/// Whether the signer set works: it signs a test action, and garm accepts the signature and
/// spends the approval once, as it would a real one.
pub fn test(history: &mut History, human: &dyn Human, ttl: Ttl, now: Millis) -> Result<bool, HumanError> {
    match history.state().signing() {
        None => return Err(HumanError::Refused(Refused::NotChosen)),
        Some(Signing::Off) => return Err(HumanError::Refused(Refused::SigningOff)),
        Some(Signing::Signer(_)) => {}
    }
    let action = Action { kind: TEST_KIND.into(), params: BTreeMap::from([("test".to_owned(), hex::encode(mint_nonce().map_err(|e| HumanError::Failed(e.to_string()))?))]) };
    let id = match answer(history, Call::Request { action: action.clone(), by: None, reuse: false }, now)? {
        Answer::Asked { request, .. } => request.id,
        other => return Err(unexpected(&other)),
    };
    approve(history, human, &id, ttl, now)?;
    match answer(history, Call::Spend { action, by: None }, now)? {
        Answer::Spent { spent, .. } => Ok(spent),
        other => Err(unexpected(&other)),
    }
}

/// What the gate answered: the action may run now, its approval spent; or it waits on request `id`.
#[derive(Debug, PartialEq, Eq)]
pub enum Gate {
    Allowed { id: RequestId },
    Asked { id: RequestId, new: bool },
}

/// The one step a tool takes before an action: spend an approval of exactly this action, or ask
/// for one. Asking again for the same action reuses the request already waiting.
pub fn gate(history: &mut History, action: Action, by: Option<String>, now: Millis) -> Result<Gate, HumanError> {
    if let Answer::Spent { spent: true, id: Some(id) } = answer(history, Call::Spend { action: action.clone(), by: by.clone() }, now)? {
        return Ok(Gate::Allowed { id });
    }
    match answer(history, Call::Request { action, by, reuse: true }, now)? {
        Answer::Asked { request, new } => Ok(Gate::Asked { id: request.id, new }),
        other => Err(unexpected(&other)),
    }
}

/// The terminal garm runs in, opened directly: never stdin, which a program can fill.
fn terminal() -> std::io::Result<(std::fs::File, std::fs::File)> {
    let (input, output) = if cfg!(windows) { ("CONIN$", "CONOUT$") } else { ("/dev/tty", "/dev/tty") };
    Ok((std::fs::OpenOptions::new().read(true).open(input)?, std::fs::OpenOptions::new().write(true).open(output)?))
}

/// Ask `question` on the terminal; yes only for `y` or `yes`.
pub fn ask_terminal(question: &str) -> Result<bool, String> {
    let (input, mut output) = terminal().map_err(|e| format!("no terminal to ask on: {e}"))?;
    write!(output, "{question} [y/N] ").and_then(|()| output.flush()).map_err(|e| e.to_string())?;
    let mut line = String::new();
    BufReader::new(input).read_line(&mut line).map_err(|e| e.to_string())?;
    Ok(matches!(line.trim().to_ascii_lowercase().as_str(), "y" | "yes"))
}
