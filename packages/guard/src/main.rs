//! orch-guard's command line. orch runs it; the human meets it only as the PIN prompt orch hands
//! the terminal to.
//!
//!   orch-guard enroll --signer <kind> --key-name <name>
//!       make the human's key; prints its public half as JSON
//!   orch-guard sign --signer <kind> --key-name <name>
//!       stdin: {"nonce": hex, "action": {"kind", "params"}}. Shows the action from the bytes it
//!       signs, asks for the PIN, prints the signature as hex
//!   orch-guard forget --signer <kind> --key-name <name>
//!       delete the human's key
//!   orch-guard verify
//!       stdin: orchd's question as JSON; prints the verdict as JSON
//!
//! Plumbing, run by orch-guard itself across WSL interop: key-enroll, key-sign and key-forget, each
//! with `--signer <kind> --key-name <name> [--pin-stdin]`, the PIN as the first line of stdin.

use std::collections::{BTreeMap, HashSet};
use std::io::Read;
use std::process::ExitCode;

use orch_guard::config::SignerKind;
use orch_guard::consent::{verify, Challenge, Refusal, Verdict};
use orch_guard::keys::{action_digest, canonical_action, message, present, EnrolledKey};
use orch_guard::pin::{terminal_pin, PinSource};
use orch_guard::signer::{signer, Signer, SignerError};
use orch_guard::CANCELLED_EXIT;

const USAGE: &str = "orch-guard is orch's grant signer, and orch runs it. Set your signer with `orch settings`, and approve a grant with `orch grant <id>`.";

struct Args(Vec<String>);

impl Args {
    fn flag(&self, name: &str) -> Option<String> {
        self.0.iter().position(|a| a == name).and_then(|i| self.0.get(i + 1)).cloned()
    }

    fn has(&self, name: &str) -> bool {
        self.0.iter().any(|a| a == name)
    }

    fn required(&self, name: &str) -> Result<String, String> {
        self.flag(name).ok_or_else(|| format!("{name} is required\n{USAGE}"))
    }

    fn kind(&self) -> Result<SignerKind, String> {
        let name = self.required("--signer")?;
        SignerKind::parse(&name).ok_or_else(|| format!("no signer {name}: tpm, pin or hello"))
    }

    /// The signer the flags name, asking for its PIN with `pin`.
    fn signer(&self, pin: PinSource) -> Result<Box<dyn Signer>, Failure> {
        Ok(signer(self.kind()?, &self.required("--key-name")?, pin)?)
    }
}

enum Failure {
    Cancelled,
    /// The reason is printed already.
    Reported,
    Error(String),
}

impl From<String> for Failure {
    fn from(e: String) -> Self {
        Failure::Error(e)
    }
}

impl From<SignerError> for Failure {
    fn from(e: SignerError) -> Self {
        match e {
            SignerError::Cancelled => Failure::Cancelled,
            SignerError::Reported => Failure::Reported,
            other => Failure::Error(other.to_string()),
        }
    }
}

fn stdin_text() -> Result<String, String> {
    let mut input = String::new();
    std::io::stdin().read_to_string(&mut input).map_err(|e| e.to_string())?;
    Ok(input)
}

fn bytes32(field: &str, hex_text: &str) -> Result<[u8; 32], String> {
    hex::decode(hex_text).ok().and_then(|bytes| bytes.try_into().ok()).ok_or_else(|| format!("{field} is not 32 bytes of hex"))
}

fn enroll(args: &Args) -> Result<(), Failure> {
    let key = args.signer(terminal_pin())?.enroll()?;
    println!("{}", serde_json::to_string(&key).map_err(|e| e.to_string())?);
    Ok(())
}

/// What orch asks the human to sign: the challenge's nonce, and the action as data.
#[derive(serde::Deserialize)]
struct Signing {
    nonce: String,
    action: Action,
}

#[derive(serde::Deserialize)]
struct Action {
    kind: String,
    params: BTreeMap<String, String>,
}

/// Sign one grant: the action is shown from the same data its digest covers, so what the human
/// reads is exactly what the signature approves.
fn sign(args: &Args) -> Result<(), Failure> {
    let signing: Signing = serde_json::from_str(&stdin_text()?).map_err(|e| format!("orch sent nothing orch-guard signs: {e}"))?;
    let nonce = bytes32("nonce", &signing.nonce)?;
    let digest = action_digest(canonical_action(&signing.action.kind, &signing.action.params).as_bytes());
    eprintln!("\nYour signature approves exactly this:\n\n    {}", signing.action.kind);
    for (name, value) in &signing.action.params {
        eprintln!("      {name}: {value}");
    }
    eprintln!();
    let signature = args.signer(terminal_pin())?.sign(&message(&nonce, &digest))?;
    println!("{}", hex::encode(signature));
    Ok(())
}

fn forget(args: &Args) -> Result<(), Failure> {
    Ok(args.signer(terminal_pin())?.forget()?)
}

/// The question orchd asks `orch-guard verify`, as JSON on stdin.
#[derive(serde::Deserialize)]
struct Question {
    /// The key orchd holds as the human's.
    key: EnrolledKey,
    /// The challenge orchd issued under the presented nonce; null when it issued none.
    challenge: Option<IssuedChallenge>,
    nonce: String,
    digest: String,
    signature: String,
    spent: bool,
    now: u64,
}

#[derive(serde::Deserialize)]
struct IssuedChallenge {
    nonce: String,
    digest: String,
    expires: u64,
}

fn refusal_name(why: Refusal) -> &'static str {
    match why {
        Refusal::Unissued => "unissued",
        Refusal::Replay => "replay",
        Refusal::Expired => "expired",
        Refusal::OtherAction => "other-action",
        Refusal::OtherKey => "other-key",
        Refusal::Unverified => "unverified",
    }
}

/// orchd's question answered by the verifier the laws hold to the model: the signature decoded
/// against the key orchd holds, then `consent::verify`.
fn verify_question() -> Result<(), Failure> {
    let question: Question = serde_json::from_str(&stdin_text()?).map_err(|e| format!("the question is not JSON orch-guard reads: {e}"))?;
    let nonce = bytes32("nonce", &question.nonce)?;
    let digest = bytes32("digest", &question.digest)?;
    let signature = hex::decode(&question.signature).map_err(|e| format!("the signature is not hex: {e}"))?;
    let verdict = match question.challenge {
        None => Verdict::Refused(Refusal::Unissued),
        Some(issued) => {
            let challenge = Challenge { nonce: bytes32("challenge nonce", &issued.nonce)?, digest: bytes32("challenge digest", &issued.digest)?, expires: issued.expires };
            let presented = present(std::slice::from_ref(&question.key), nonce, digest, &signature).map_err(|e| e.to_string())?;
            let spent = if question.spent { HashSet::from([nonce]) } else { HashSet::new() };
            verify(&challenge, &presented, &spent, question.now)
        }
    };
    let answer = match verdict {
        Verdict::Consented(digest) => serde_json::json!({ "consented": hex::encode(digest) }),
        Verdict::Refused(why) => serde_json::json!({ "refused": refusal_name(why) }),
    };
    println!("{answer}");
    Ok(())
}

/// The plumbing verbs: one signer step, for orch-guard's other side of WSL interop.
fn plumbing(verb: &str, args: &Args) -> Result<(), Failure> {
    let input = stdin_text()?;
    let mut lines = input.lines();
    let pin: PinSource = if args.has("--pin-stdin") {
        let pin = lines.next().unwrap_or_default().to_owned();
        Box::new(move |_| Ok(pin.clone()))
    } else {
        terminal_pin()
    };
    let signer = args.signer(pin)?;
    match verb {
        "key-enroll" => println!("{}", serde_json::to_string(&signer.enroll()?).map_err(|e| e.to_string())?),
        "key-sign" => {
            let bytes = hex::decode(lines.next().unwrap_or_default().trim()).map_err(|e| format!("the message is not hex: {e}"))?;
            println!("{}", hex::encode(signer.sign(&bytes)?));
        }
        _ => signer.forget()?,
    }
    Ok(())
}

fn main() -> ExitCode {
    let args = Args(std::env::args().skip(1).collect());
    let result = match args.0.first().map(String::as_str) {
        Some("enroll") => enroll(&args),
        Some("sign") => sign(&args),
        Some("forget") => forget(&args),
        Some("verify") => verify_question(),
        Some(verb @ ("key-enroll" | "key-sign" | "key-forget")) => plumbing(verb, &args),
        _ => Err(Failure::Error(USAGE.into())),
    };
    match result {
        Ok(()) => ExitCode::SUCCESS,
        Err(Failure::Cancelled) => {
            eprintln!("orch-guard: not approved: you did not sign");
            ExitCode::from(u8::try_from(CANCELLED_EXIT).unwrap_or(1))
        }
        Err(Failure::Reported) => ExitCode::FAILURE,
        Err(Failure::Error(e)) => {
            eprintln!("orch-guard: {e}");
            ExitCode::FAILURE
        }
    }
}