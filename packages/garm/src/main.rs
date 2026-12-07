//! garm's command line: the person's verbs, the gate a tool calls, the JSON protocol, and the
//! signer steps a client runs when it drives the approval itself.
//!
//! The person:
//!   garm signing [off|tpm|pin|hello]  how grants are approved; with a choice, change it
//!   garm pending                      what waits for approval
//!   garm approve <id>                 approve it: the signer signs, or with signing off you answer
//!   garm deny <id>
//!   garm test                         sign a test action and check garm accepts it
//!
//! A tool, before an action:
//!   garm gate <kind> [name=value ...] [--by <who>]
//!       exit 0: approved, and the approval is spent. Exit 2: waiting on request <id>, printed.
//!
//! Any program, by JSON:
//!   garm call
//!       stdin: one call as JSON (see PROTOCOL.md); prints {"ok": answer} or {"refused": {"code", "message"}}
//!
//! A client that drives the approval itself:
//!   garm enroll|sign|forget --signer <kind> --key-name <name>
//!   key-enroll, key-sign and key-forget, run by garm itself across WSL interop, each with
//!   `--signer <kind> --key-name <name> [--pin-stdin]`, the PIN as the first line of stdin.

use std::collections::BTreeMap;
use std::io::Read;
use std::process::ExitCode;
use std::time::{SystemTime, UNIX_EPOCH};

use garm::config::{garm_dir, key_name, ttl, SignerKind};
use garm::call::{answer, Call, CallFailure};
use garm::grants::{Action, Choice, Millis, Signing};
use garm::history::History;
use garm::human::{self, ask_terminal, describe, Gate, Human, HumanError};
use garm::keys::message;
use garm::pin::{terminal_pin, PinSource};
use garm::signer::{signer, Signer, SignerError};
use garm::{ASKED_EXIT, CANCELLED_EXIT};

const USAGE: &str = "usage:
  garm signing [off|tpm|pin|hello]  how grants are approved; with a choice, change it
  garm pending                      what waits for approval
  garm approve <id>                 approve it
  garm deny <id>                    deny it
  garm test                         check the signer works
  garm gate <kind> [name=value ...] [--by <who>]
                                    before an action: exit 0 if approved, 2 if it waits
  garm call                         one JSON call on stdin (PROTOCOL.md)";

/// The flags that take a value.
const VALUED_FLAGS: &[&str] = &["--signer", "--key-name", "--by"];

struct Args(Vec<String>);

impl Args {
    fn flag(&self, name: &str) -> Option<String> {
        self.0.iter().position(|a| a == name).and_then(|i| self.0.get(i + 1)).cloned()
    }

    /// The words after the verb that are not a flag or a flag's value.
    fn words(&self) -> Vec<String> {
        let mut words = Vec::new();
        let mut rest = self.0.iter().skip(1);
        while let Some(word) = rest.next() {
            if word.starts_with("--") {
                if VALUED_FLAGS.contains(&word.as_str()) { rest.next(); }
            } else {
                words.push(word.clone());
            }
        }
        words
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
    /// The gate recorded a request; the action waits for approval.
    Asked,
    /// The reason is printed already.
    Reported,
    Error(String),
}

impl From<String> for Failure {
    fn from(e: String) -> Self {
        Failure::Error(e)
    }
}

impl From<HumanError> for Failure {
    fn from(e: HumanError) -> Self {
        match e {
            HumanError::Signer(e) => e.into(),
            other => Failure::Error(other.to_string()),
        }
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

fn now() -> Result<Millis, String> {
    let now = SystemTime::now().duration_since(UNIX_EPOCH).map_err(|e| e.to_string())?.as_millis();
    u64::try_from(now).map_err(|e| e.to_string())
}

/// The history in garm's folder.
fn history() -> Result<History, String> {
    History::open(&garm_dir()?).map_err(|e| e.to_string())
}

/// The person at this terminal: the PIN prompt and the yes/no both read the terminal itself.
struct TerminalHuman;

impl Human for TerminalHuman {
    fn signer(&self, kind: SignerKind, key_name: &str) -> Result<Box<dyn Signer>, SignerError> {
        signer(kind, key_name, terminal_pin())
    }

    fn show(&self, action: &Action) {
        eprintln!("\nApproving exactly this:\n\n{}", describe(action));
    }

    fn confirm(&self) -> Result<bool, String> {
        ask_terminal("Approve it?")
    }
}

fn choice(name: &str) -> Result<Choice, String> {
    Choice::parse(name).ok_or_else(|| format!("no choice {name}: off, tpm, pin or hello"))
}

fn show_signing(signing: Option<&Signing>) -> String {
    match signing {
        None => "not chosen: no grant is approved until you choose. Run: garm signing <off|tpm|pin|hello>".into(),
        Some(Signing::Off) => "off, by your choice: your answer at the terminal approves a grant".into(),
        Some(Signing::Signer(keyed)) => format!("{}, key {}: only its signature approves a grant", keyed.signer.name(), keyed.key_name),
    }
}

fn signing_verb(args: &Args) -> Result<(), Failure> {
    let mut history = history()?;
    match args.words().first() {
        None => println!("{}", show_signing(human::signing(&history).as_ref())),
        Some(name) => {
            let set = human::choose(&mut history, &TerminalHuman, choice(name)?, &key_name(), ttl()?, now()?)?;
            println!("signing is {}", show_signing(Some(&set)));
        }
    }
    Ok(())
}

fn pending_verb() -> Result<(), Failure> {
    let mut history = history()?;
    let waiting = human::pending(&mut history, now()?)?;
    if waiting.is_empty() {
        println!("nothing waits for approval");
    }
    for request in waiting {
        let by = request.by.map(|by| format!(" (asked by {by})")).unwrap_or_default();
        print!("{}{by}\n{}", request.id, describe(&request.action));
    }
    if human::signing(&history).is_none() {
        eprintln!("signing is {}", show_signing(None));
    }
    Ok(())
}

/// The request id a verb takes.
fn request_id(args: &Args) -> Result<String, String> {
    args.words().first().cloned().ok_or_else(|| format!("which request? garm pending lists them\n{USAGE}"))
}

fn approve_verb(args: &Args) -> Result<(), Failure> {
    let id = request_id(args)?;
    let mut history = history()?;
    human::approve(&mut history, &TerminalHuman, &id, ttl()?, now()?)?;
    println!("approved {id}: it runs once");
    Ok(())
}

fn deny_verb(args: &Args) -> Result<(), Failure> {
    let id = request_id(args)?;
    human::deny(&mut history()?, &id, now()?)?;
    println!("denied {id}");
    Ok(())
}

fn test_verb() -> Result<(), Failure> {
    let mut history = history()?;
    if human::test(&mut history, &TerminalHuman, ttl()?, now()?)? {
        println!("your signer works: garm checked your signature and spent the approval once");
        Ok(())
    } else {
        Err(Failure::Error("garm did not accept the signed test approval".into()))
    }
}

/// The action a gate names: its kind, then `name=value` parameters.
fn gate_action(words: &[String]) -> Result<Action, String> {
    let (kind, params) = words.split_first().ok_or_else(|| format!("which action? give its kind\n{USAGE}"))?;
    let params = params.iter().map(|param| param.split_once('=').map(|(name, value)| (name.to_owned(), value.to_owned())).ok_or_else(|| format!("{param} is not name=value"))).collect::<Result<BTreeMap<_, _>, _>>()?;
    Ok(Action { kind: kind.clone(), params })
}

fn gate_verb(args: &Args) -> Result<(), Failure> {
    let action = gate_action(&args.words())?;
    let mut history = history()?;
    match human::gate(&mut history, action, args.flag("--by"), now()?)? {
        Gate::Allowed { id } => {
            println!("allowed {id}");
            Ok(())
        }
        Gate::Asked { id, .. } => {
            println!("asked {id}");
            eprintln!("garm: this needs your approval: garm approve {id}");
            if human::signing(&history).is_none() {
                eprintln!("garm: signing is {}", show_signing(None));
            }
            Err(Failure::Asked)
        }
    }
}

/// One call on the history in garm's folder.
fn call() -> Result<(), Failure> {
    let call: Call = serde_json::from_str(&stdin_text()?).map_err(|e| format!("the call is not one garm takes: {e}"))?;
    let mut history = history()?;
    let printed = match answer(&mut history, call, now()?) {
        Ok(answer) => serde_json::json!({ "ok": answer }),
        Err(CallFailure::Refused(why)) => serde_json::json!({ "refused": { "code": why.code(), "message": why.to_string() } }),
        Err(CallFailure::History(e)) => return Err(e.to_string().into()),
        Err(CallFailure::Random(e)) => return Err(e.to_string().into()),
    };
    println!("{printed}");
    Ok(())
}

/// What a client asks the human to sign: the challenge's nonce, and the action as data.
#[derive(serde::Deserialize)]
struct SignRequest {
    nonce: String,
    action: Action,
}

/// Sign one grant: the action is shown from the same data its digest covers, so what the human
/// reads is exactly what the signature approves.
fn sign(args: &Args) -> Result<(), Failure> {
    let request: SignRequest = serde_json::from_str(&stdin_text()?).map_err(|e| format!("stdin holds nothing garm signs: {e}"))?;
    let nonce = bytes32("nonce", &request.nonce)?;
    TerminalHuman.show(&request.action);
    let signature = args.signer(terminal_pin())?.sign(&message(&nonce, &request.action.digest()))?;
    println!("{}", hex::encode(signature));
    Ok(())
}

fn forget(args: &Args) -> Result<(), Failure> {
    Ok(args.signer(terminal_pin())?.forget()?)
}

/// The plumbing verbs: one signer step, for garm's other side of WSL interop.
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
        Some("call") => call(),
        Some("signing") => signing_verb(&args),
        Some("pending") => pending_verb(),
        Some("approve") => approve_verb(&args),
        Some("deny") => deny_verb(&args),
        Some("test") => test_verb(),
        Some("gate") => gate_verb(&args),
        Some(verb @ ("key-enroll" | "key-sign" | "key-forget")) => plumbing(verb, &args),
        _ => Err(Failure::Error(USAGE.into())),
    };
    match result {
        Ok(()) => ExitCode::SUCCESS,
        Err(Failure::Cancelled) => {
            eprintln!("garm: not approved: you did not sign");
            ExitCode::from(u8::try_from(CANCELLED_EXIT).unwrap_or(1))
        }
        Err(Failure::Asked) => ExitCode::from(u8::try_from(ASKED_EXIT).unwrap_or(2)),
        Err(Failure::Reported) => ExitCode::FAILURE,
        Err(Failure::Error(e)) => {
            eprintln!("garm: {e}");
            ExitCode::FAILURE
        }
    }
}