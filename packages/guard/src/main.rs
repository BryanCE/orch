//! orch-guard's command line.
//!
//!   orch-guard setup --signer tpm|pin|hello [--windows-exe <path>]
//!   orch-guard grant <id>
//!   orch-guard try "<action>"
//!   orch-guard status
//!   orch-guard forget
//!
//! orchd runs `orch-guard verify` to check a signature: the question as JSON on stdin, the verdict
//! as JSON on stdout.
//!
//! Plumbing, run by orch-guard itself across WSL interop: key-enroll, key-sign and key-forget, each
//! with `--signer <kind> --key-name <name> [--pin-stdin]`, the PIN as the first line of stdin.

use std::io::Read;
use std::path::PathBuf;
use std::process::ExitCode;
use std::time::{SystemTime, UNIX_EPOCH};

use std::collections::HashSet;

use orch_guard::config::{paths, Config, Paths, SignerKind};
use orch_guard::consent::{verify, Challenge, Refusal, Verdict};
use orch_guard::keys::{action_digest, message, present, EnrolledKey};
use orch_guard::ledger::Ledger;
use orch_guard::pin::{terminal_pin, PinSource};
use orch_guard::signer::{signer, Signer, SignerError};
use orch_guard::CANCELLED_EXIT;

const USAGE: &str = "usage:
  orch-guard setup --signer tpm|pin|hello [--windows-exe <path>]
                                  pick how you prove it is you, and make the key
  orch-guard grant <id>           approve one orch grant request with your proof
  orch-guard try \"<action>\"       approve one action, and see the approval checked
  orch-guard status               what is set up, and where
  orch-guard forget               delete the key and the settings";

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

fn now_ms() -> u64 {
    SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_millis()).unwrap_or(0).try_into().unwrap_or(u64::MAX)
}

fn read_json<T: serde::de::DeserializeOwned>(path: &PathBuf, what: &str) -> Result<T, String> {
    let text = std::fs::read_to_string(path).map_err(|_| format!("orch-guard is not set up: no {what} at {}. Run `orch-guard setup`", path.display()))?;
    serde_json::from_str(&text).map_err(|e| format!("{} is not {what}: {e}", path.display()))
}

fn write_json<T: serde::Serialize>(path: &PathBuf, value: &T) -> Result<(), String> {
    let text = serde_json::to_string_pretty(value).map_err(|e| e.to_string())?;
    std::fs::write(path, text).map_err(|e| format!("cannot write {}: {e}", path.display()))
}

fn configured(paths: &Paths, config: &Config, pin: PinSource) -> Result<Box<dyn Signer>, String> {
    signer(config.signer, &config.key_name, config.windows_exe.as_deref(), &paths.sealed, pin).map_err(|e| e.to_string())
}

fn setup(args: &Args) -> Result<(), Failure> {
    let paths = paths()?;
    let config = Config::new(args.kind()?, args.flag("--windows-exe").map(PathBuf::from));
    if let Some(dir) = paths.config.parent() {
        std::fs::create_dir_all(dir).map_err(|e| format!("cannot make {}: {e}", dir.display()))?;
    }
    println!("Setting up orch-guard with {}.", config.signer.describe());
    let key = configured(&paths, &config, terminal_pin())?.enroll()?;
    write_json(&paths.key, &key)?;
    write_json(&paths.config, &config)?;
    println!("\nDone. orch-guard now asks for your proof before a human-only action.");
    println!("  settings  {}", paths.config.display());
    println!("  key       {}", paths.key.display());
    println!("\nTry it:   orch-guard try \"grant command.run: rm -rf build\"");
    Ok(())
}

fn reason(why: Refusal) -> &'static str {
    match why {
        Refusal::Unissued => "orch-guard never asked for this",
        Refusal::Replay => "this approval was already used",
        Refusal::Expired => "the request timed out",
        Refusal::OtherAction => "the signature is for a different action",
        Refusal::OtherKey => "the signature is not from your key",
        Refusal::Unverified => "the key did not check it was you",
    }
}

/// One approval end to end: orch-guard asks for the action, you sign, orch-guard checks it, then
/// presents the same approval again to show a replay is refused.
fn try_once(args: &Args) -> Result<(), Failure> {
    let action = args.0.get(1).filter(|a| !a.starts_with("--")).ok_or_else(|| format!("which action?\n{USAGE}"))?.clone();
    let paths = paths()?;
    let config: Config = read_json(&paths.config, "settings")?;
    let enrolled: EnrolledKey = read_json(&paths.key, "key")?;
    let signer = configured(&paths, &config, terminal_pin())?;
    let mut ledger = Ledger::default();
    let challenge = ledger.issue(action_digest(action.as_bytes()), now_ms(), config.challenge_ttl_ms).map_err(|e| e.to_string())?;
    println!("orch-guard asks you to approve:\n\n    {action}\n");
    let signature = signer.sign(&message(&challenge.nonce, &challenge.digest))?;
    let presented = present(std::slice::from_ref(&enrolled), challenge.nonce, challenge.digest, &signature).map_err(|e| e.to_string())?;
    match ledger.consume(&presented, now_ms()) {
        Verdict::Consented(_) => println!("\n  approved       signed with your key, over exactly this action"),
        Verdict::Refused(why) => return Err(Failure::Error(format!("not approved: {}", reason(why)))),
    }
    match ledger.consume(&presented, now_ms()) {
        Verdict::Refused(_) => println!("  replay test    refused, as it should be: an approval works once"),
        Verdict::Consented(_) => return Err(Failure::Error("the same approval was accepted twice".into())),
    }
    Ok(())
}

fn status() -> Result<(), Failure> {
    let paths = paths()?;
    let config: Config = read_json(&paths.config, "settings")?;
    println!("orch-guard proves it is you with {}.", config.signer.describe());
    println!("  settings  {}", paths.config.display());
    println!("  key       {}{}", paths.key.display(), if paths.key.exists() { "" } else { "  (missing: run setup)" });
    Ok(())
}

fn forget() -> Result<(), Failure> {
    let paths = paths()?;
    let config: Config = read_json(&paths.config, "settings")?;
    configured(&paths, &config, terminal_pin())?.forget()?;
    for path in [&paths.key, &paths.config] {
        std::fs::remove_file(path).map_err(|e| format!("cannot delete {}: {e}", path.display()))?;
    }
    println!("orch-guard's key and settings are deleted.");
    Ok(())
}

/// The question orchd asks `orch-guard verify`, as JSON on stdin.
#[derive(serde::Deserialize)]
struct Question {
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

fn bytes32(field: &str, hex_text: &str) -> Result<[u8; 32], String> {
    hex::decode(hex_text).ok().and_then(|bytes| bytes.try_into().ok()).ok_or_else(|| format!("{field} is not 32 bytes of hex"))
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
/// against the enrolled key, then `consent::verify`.
fn verify_question() -> Result<(), Failure> {
    let mut input = String::new();
    std::io::stdin().read_to_string(&mut input).map_err(|e| e.to_string())?;
    let question: Question = serde_json::from_str(&input).map_err(|e| format!("the question is not JSON orch-guard reads: {e}"))?;
    let enrolled: EnrolledKey = read_json(&paths()?.key, "key")?;
    let nonce = bytes32("nonce", &question.nonce)?;
    let digest = bytes32("digest", &question.digest)?;
    let signature = hex::decode(&question.signature).map_err(|e| format!("the signature is not hex: {e}"))?;
    let verdict = match question.challenge {
        None => Verdict::Refused(Refusal::Unissued),
        Some(issued) => {
            let challenge = Challenge { nonce: bytes32("challenge nonce", &issued.nonce)?, digest: bytes32("challenge digest", &issued.digest)?, expires: issued.expires };
            let presented = present(std::slice::from_ref(&enrolled), nonce, digest, &signature).map_err(|e| e.to_string())?;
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

/// Approve one orch grant request: orchd's challenge, the action shown from the same bytes the
/// signature covers, your PIN, and only the signature back to orchd.
#[cfg(unix)]
fn grant(args: &Args) -> Result<(), Failure> {
    use orch_guard::keys::canonical_action;
    use orch_guard::orchd::call;
    use serde_json::json;
    use std::collections::BTreeMap;
    let target = args.0.get(1).filter(|a| !a.starts_with("--")).ok_or_else(|| format!("which request?\n{USAGE}"))?.clone();
    let paths = paths()?;
    let config: Config = read_json(&paths.config, "settings")?;
    let pid = std::os::unix::process::parent_id();
    let launch = std::env::var("ORCH_AGENT_ID").ok().filter(|id| !id.is_empty());
    if launch.is_none() {
        // Registered as orch's own CLI registers a terminal: by the shell it runs in.
        let token = std::fs::read_to_string(orch_guard::orchd::orch_dir()?.join("orchd.token")).map_err(|e| format!("cannot read orchd's token: {e}"))?;
        let cwd = std::env::current_dir().map_err(|e| e.to_string())?;
        call("register-session", json!({ "token": token.trim(), "pid": pid, "sessionToken": null, "harness": "cli", "cwd": cwd, "plexerEnv": {} }))?;
    }
    let caller = json!({ "launch": launch, "session": null, "pid": pid });
    let challenge = call("grant-challenge", json!({ "caller": caller, "target": target }))?;
    let field = |name: &str| challenge.get(name).cloned().ok_or_else(|| format!("orchd's challenge has no {name}"));
    let nonce = bytes32("nonce", field("nonce")?.as_str().unwrap_or_default())?;
    let kind = field("action")?.get("kind").and_then(|k| k.as_str().map(str::to_owned)).ok_or_else(|| "orchd's challenge has no action kind".to_owned())?;
    let params: BTreeMap<String, String> = serde_json::from_value(field("action")?.get("params").cloned().unwrap_or_default()).map_err(|e| format!("orchd's action params: {e}"))?;
    let digest = action_digest(canonical_action(&kind, &params).as_bytes());
    println!("orch-guard asks you to approve grant {target}:\n\n    {kind}");
    for (name, value) in &params {
        println!("      {name}: {value}");
    }
    println!();
    let signature = configured(&paths, &config, terminal_pin())?.sign(&message(&nonce, &digest))?;
    let approved = call("grant-signed", json!({ "caller": caller, "target": target, "nonce": hex::encode(nonce), "signature": hex::encode(signature) }))?;
    let expires = approved.get("expiresAt").and_then(serde_json::Value::as_u64).unwrap_or(0);
    let minutes = expires.saturating_sub(now_ms()) / 60_000;
    println!("\n  approved       grant {target}: one use, good for {minutes} more minutes");
    Ok(())
}

#[cfg(not(unix))]
fn grant(_args: &Args) -> Result<(), Failure> {
    Err(Failure::Error("orch-guard grant runs where orchd does: from WSL, Linux or macOS for now".into()))
}

/// The plumbing verbs: one signer step, for orch-guard's other side of WSL interop.
fn plumbing(verb: &str, args: &Args) -> Result<(), Failure> {
    let mut input = String::new();
    std::io::stdin().read_to_string(&mut input).map_err(|e| e.to_string())?;
    let mut lines = input.lines();
    let pin: PinSource = if args.has("--pin-stdin") {
        let pin = lines.next().unwrap_or_default().to_owned();
        Box::new(move |_| Ok(pin.clone()))
    } else {
        terminal_pin()
    };
    let paths = paths()?;
    let signer = signer(args.kind()?, &args.required("--key-name")?, None, &paths.sealed, pin)?;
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
        Some("setup") => setup(&args),
        Some("try") => try_once(&args),
        Some("grant") => grant(&args),
        Some("verify") => verify_question(),
        Some("status") => status(),
        Some("forget") => forget(),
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
