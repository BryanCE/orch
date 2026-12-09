//! Writes laws/GrantsFacts.bend and laws/SigningFacts.bend: what garm's protocol answers
//! for every probe of laws/Grants.bend and laws/Signing.bend, in the order their domains walk them.
//! Each probe runs `call::answer` on a fresh history in a temp folder. Run by `bun run laws:garm`.

use std::collections::BTreeMap;
use std::path::{Path, PathBuf};

use base64::{engine::general_purpose::STANDARD, Engine};
use garm::call::{answer, Answer, Call, SigningStep};
use garm::grants::{mint_id, signing_action, Action, Choice, Decision};
use garm::anchor::Keep;
use garm::history::{History, HISTORY_FILE};
use garm::keys::{message, Algorithm, EnrolledKey};
use p256::ecdsa::signature::Signer;
use p256::pkcs8::EncodePublicKey;

const NOW: u64 = 1_000;
const TTL: u64 = 60_000;

/// A human holding a signing key, as a TPM or PIN signer would.
struct Human { enrolled: EnrolledKey, key: p256::ecdsa::SigningKey }

impl Human {
    fn new() -> Self {
        let key = p256::ecdsa::SigningKey::random(&mut rand::thread_rng());
        let der = key.verifying_key().to_public_key_der().expect("public key");
        let enrolled = EnrolledKey { signer: "test".into(), algorithm: Algorithm::EcdsaP256Sha256, public_key: STANDARD.encode(der.as_bytes()), always_verified: true };
        Self { enrolled, key }
    }

    fn sign(&self, nonce: &[u8; 32], action: &Action) -> Vec<u8> {
        let signature: p256::ecdsa::Signature = self.key.sign(&message(nonce, &action.digest()));
        signature.to_der().as_bytes().to_vec()
    }
}

/// A fresh history in its own temp folder, handed to `probe`, then removed.
fn fresh<T>(probe: impl FnOnce(&mut History) -> T) -> T {
    let dir: PathBuf = std::env::temp_dir().join(format!("garm-facts-{}", mint_id().expect("id")));
    let mut history = History::kept(&dir, Keep::at(&dir.join("keep")).expect("keep")).expect("history");
    let result = probe(&mut history);
    std::fs::remove_dir_all(&dir).expect("remove the probe's folder");
    result
}

fn call(history: &mut History, call: Call) -> Result<Answer, String> {
    answer(history, call, NOW).map_err(|failure| format!("{failure:?}"))
}

fn choose(history: &mut History, to: Choice, key: Option<EnrolledKey>) {
    match call(history, Call::SetSigning { to, key_name: "k".into(), key }) {
        Ok(Answer::Signing(SigningStep::Set { .. })) => {}
        other => panic!("choosing {to:?}: {other:?}"),
    }
}

fn ask(history: &mut History, action: &Action) -> String {
    match call(history, Call::Request { action: action.clone(), by: None, reuse: false }) {
        Ok(Answer::Asked { request, .. }) => request.id,
        other => panic!("asking: {other:?}"),
    }
}

fn approve(history: &mut History, id: &str) -> Result<Answer, String> {
    call(history, Call::Approve { id: id.into(), ttl_ms: TTL })
}

/// Ask for `action` and approve it with the human's signature.
fn sign(history: &mut History, human: &Human, action: &Action) {
    let id = ask(history, action);
    let nonce = match call(history, Call::Challenge { id: id.clone(), ttl_ms: TTL }) {
        Ok(Answer::Challenged { nonce, .. }) => nonce,
        other => panic!("challenging: {other:?}"),
    };
    let signed = call(history, Call::ApproveSigned { id, nonce, signature: human.sign(&nonce, action), ttl_ms: TTL });
    assert!(signed.is_ok(), "signed approval: {signed:?}");
}

/// Turn a set signer off, with its signature.
fn turn_off(history: &mut History, human: &Human) {
    sign(history, human, &signing_action(Choice::Off));
    choose(history, Choice::Off, None);
}

fn ssh(n: u32) -> Action {
    Action { kind: "shell.exec".into(), params: BTreeMap::from([("command".into(), format!("ssh probe{n}"))]) }
}

fn bool_term(b: bool) -> &'static str {
    if b { "True{}" } else { "False{}" }
}

fn write(model: &str, comment: &str, def: &str, row_type: &str, rows: &[String]) -> String {
    format!("# {comment}\ndef {def}() -> List<{model}.{row_type}>:\n  [\n{}\n  ]\n", rows.join(",\n"))
}

fn save(file: &str, imports: &str, defs: &[String]) {
    let text = format!(
        "# Written by examples/grant_facts.rs from the code. Never edit it: it is written again every run.\nimport Base\n{imports}\n\n{}",
        defs.join("\n"),
    );
    let path = Path::new(env!("CARGO_MANIFEST_DIR")).join("laws").join(file);
    std::fs::write(&path, text).unwrap_or_else(|e| panic!("cannot write {}: {e}", path.display()));
}

// ── Grants ──────────────────────────────────────────────────────────────────────────────

#[derive(Clone, Copy)]
enum GrantEvent { Approve, Deny, Spend }

/// Apply one event to request `id` for `action`: whether garm took it.
fn apply(history: &mut History, id: &str, action: &Action, event: GrantEvent) -> bool {
    match event {
        GrantEvent::Approve => approve(history, id).is_ok(),
        GrantEvent::Deny => call(history, Call::Deny { id: id.into() }).is_ok(),
        GrantEvent::Spend => matches!(call(history, Call::Spend { action: action.clone(), by: None }), Ok(Answer::Spent { spent: true, .. })),
    }
}

fn decision_term(decision: &Decision) -> &'static str {
    match decision {
        Decision::Pending => "Grants.GrantPending{}",
        Decision::Approved { .. } => "Grants.GrantApproved{}",
        Decision::Denied => "Grants.GrantDenied{}",
        Decision::Spent => "Grants.GrantSpent{}",
    }
}

fn grant_rows() -> Vec<String> {
    let froms: [(&str, &[GrantEvent]); 4] = [
        ("GrantPending", &[]),
        ("GrantApproved", &[GrantEvent::Approve]),
        ("GrantDenied", &[GrantEvent::Deny]),
        ("GrantSpent", &[GrantEvent::Approve, GrantEvent::Spend]),
    ];
    let events = [(GrantEvent::Approve, "GrantApprove"), (GrantEvent::Deny, "GrantDeny"), (GrantEvent::Spend, "GrantSpend")];
    let mut rows = Vec::new();
    for (n, (from, path)) in (0u32..).zip(froms) {
        for (event, event_term) in events {
            rows.push(fresh(|history| {
                choose(history, Choice::Off, None);
                let action = ssh(n);
                let id = ask(history, &action);
                for step in path { assert!(apply(history, &id, &action, *step), "driving to {from}"); }
                let step = if apply(history, &id, &action, event) {
                    format!("Grants.GrantMoved{{{}}}", decision_term(&history.state().entry(&id).expect("entry").decision))
                } else {
                    "Grants.GrantRefused{}".to_string()
                };
                format!("    Grants.GrantRow{{Grants.{from}{{}}, Grants.{event_term}{{}}, {step}}}")
            }));
        }
    }
    rows
}

// ── Signing ─────────────────────────────────────────────────────────────────────────────

#[derive(Clone, Copy)]
enum Holder { None, Off, Set }
#[derive(Clone, Copy)]
enum Approval { None, Unsigned, Signed }
#[derive(Clone, Copy)]
enum Change { Off, Keyed, Unkeyed }

fn holder_term(holder: Holder) -> &'static str {
    match holder { Holder::None => "Signing.HolderNone{}", Holder::Off => "Signing.HolderOff{}", Holder::Set => "Signing.HolderSet{}" }
}

/// Bring a fresh history to `holder`, holding `approval` of `action`.
fn hold(history: &mut History, human: &Human, holder: Holder, approval: Approval, action: &Action) {
    let set = |history: &mut History| choose(history, Choice::Tpm, Some(human.enrolled.clone()));
    match (holder, approval) {
        (Holder::None, _) => {}
        (Holder::Off, Approval::None) => choose(history, Choice::Off, None),
        (Holder::Off, Approval::Unsigned) => {
            choose(history, Choice::Off, None);
            let id = ask(history, action);
            assert!(approve(history, &id).is_ok(), "plain approval with signing off");
        }
        (Holder::Off, Approval::Signed) => { set(history); sign(history, human, action); turn_off(history, human); }
        (Holder::Set, Approval::None) => set(history),
        (Holder::Set, Approval::Unsigned) => {
            choose(history, Choice::Off, None);
            let id = ask(history, action);
            assert!(approve(history, &id).is_ok(), "plain approval with signing off");
            set(history);
        }
        (Holder::Set, Approval::Signed) => { set(history); sign(history, human, action); }
    }
}

fn signing_rows(human: &Human, other: &Human) -> Vec<String> {
    let cells: [(Holder, Approval); 7] = [
        (Holder::None, Approval::None),
        (Holder::Off, Approval::None), (Holder::Off, Approval::Unsigned), (Holder::Off, Approval::Signed),
        (Holder::Set, Approval::None), (Holder::Set, Approval::Unsigned), (Holder::Set, Approval::Signed),
    ];
    let mut rows = Vec::new();
    for (holder, approval) in cells {
        for change in [Change::Off, Change::Keyed, Change::Unkeyed] {
            let to = match change { Change::Off => Choice::Off, _ => Choice::Tpm };
            let key = match change { Change::Keyed => Some(other.enrolled.clone()), _ => None };
            rows.push(fresh(|history| {
                hold(history, human, holder, approval, &signing_action(to));
                let before = history.state().signing().cloned();
                let outcome = match call(history, Call::SetSigning { to, key_name: "k".into(), key }) {
                    Ok(Answer::Signing(SigningStep::NeedsApproval { .. })) => "Signing.OutcomeNeedsApproval{}",
                    Ok(Answer::Signing(SigningStep::Ready { .. })) => "Signing.OutcomeReady{}",
                    Ok(Answer::Signing(SigningStep::Set { .. })) => "Signing.OutcomeSet{}",
                    other => panic!("setting the signer: {other:?}"),
                };
                let changed = history.state().signing().cloned() != before;
                let approval_term = match approval { Approval::None => "Signing.ApprovalNone{}", Approval::Unsigned => "Signing.ApprovalUnsigned{}", Approval::Signed => "Signing.ApprovalSigned{}" };
                let change_term = match change { Change::Off => "Signing.ToOff{}", Change::Keyed => "Signing.ToKeyed{}", Change::Unkeyed => "Signing.ToUnkeyed{}" };
                format!("    Signing.SigningRow{{{}, {approval_term}, {change_term}, {outcome}, {}}}", holder_term(holder), bool_term(changed))
            }));
        }
    }
    rows
}

fn admit_rows(human: &Human) -> Vec<String> {
    let action = ssh(0);
    let mut rows = Vec::new();
    for holder in [Holder::None, Holder::Off, Holder::Set] {
        for (approval, term) in [(Approval::Unsigned, "Signing.AdmitUnsigned{}"), (Approval::Signed, "Signing.AdmitSigned{}")] {
            rows.push(fresh(|history| {
                match holder {
                    // Nothing is chosen: a plain approval and a challenge are both refused.
                    Holder::None => {
                        let id = ask(history, &action);
                        let _ = match approval {
                            Approval::Signed => call(history, Call::Challenge { id, ttl_ms: TTL }),
                            _ => approve(history, &id),
                        };
                    }
                    _ => hold(history, human, holder, approval, &action),
                }
                let granted = match call(history, Call::Admit { action: action.clone() }) {
                    Ok(Answer::Admitted { granted }) => granted,
                    other => panic!("admitting: {other:?}"),
                };
                format!("    Signing.AdmitRow{{{}, {term}, {}}}", holder_term(holder), bool_term(granted))
            }));
        }
    }
    rows
}

fn plain_rows(human: &Human) -> Vec<String> {
    [Holder::None, Holder::Off, Holder::Set].into_iter().map(|holder| fresh(|history| {
        hold(history, human, holder, Approval::None, &ssh(0));
        let id = ask(history, &ssh(0));
        let accepted = approve(history, &id).is_ok();
        format!("    Signing.PlainRow{{{}, {}}}", holder_term(holder), bool_term(accepted))
    })).collect()
}

fn bind_rows() -> Vec<String> {
    [(true, false), (true, true), (false, false), (false, true)].into_iter().map(|(same, spend)| fresh(|history| {
        choose(history, Choice::Off, None);
        let id = ask(history, &ssh(1));
        assert!(approve(history, &id).is_ok(), "plain approval with signing off");
        let action = if same { ssh(1) } else { ssh(2) };
        let result = if spend {
            matches!(call(history, Call::Spend { action, by: None }), Ok(Answer::Spent { spent: true, .. }))
        } else {
            matches!(call(history, Call::Admit { action }), Ok(Answer::Admitted { granted: true }))
        };
        let use_term = if spend { "Signing.UseSpend{}" } else { "Signing.UseAdmit{}" };
        format!("    Signing.BindRow{{{}, {use_term}, {}}}", bool_term(same), bool_term(result))
    })).collect()
}

// ── Rollback ────────────────────────────────────────────────────────────────────────────

#[derive(Clone, Copy)]
enum Tamper { Untouched, CutTail, CopyBack, Deleted, Forged, Crash }

fn tamper_term(tamper: Tamper) -> &'static str {
    match tamper { Tamper::Untouched => "Rollback.Untouched{}", Tamper::CutTail => "Rollback.CutTail{}", Tamper::CopyBack => "Rollback.CopyBack{}", Tamper::Deleted => "Rollback.Deleted{}", Tamper::Forged => "Rollback.Forged{}", Tamper::Crash => "Rollback.Crash{}" }
}

/// One history with its keep in another folder: an approval made and spent, then the history
/// tampered with as `tamper` says. Whether garm opened it again, and whether the spent approval
/// passed a second time.
fn rollback_row(tamper: Tamper) -> String {
    let base = std::env::temp_dir().join(format!("garm-facts-rollback-{}", mint_id().expect("id")));
    let dir = base.join("history");
    let keep_dir = base.join("keep");
    let anchor_path = keep_dir.join("mark");
    let open = || History::kept(&dir, Keep::at(&keep_dir).expect("keep"));
    let file = dir.join(HISTORY_FILE);
    let action = ssh(1);
    // An open history holds its file locked, and Windows refuses a read of a locked file: the
    // snapshot is taken with the history closed.
    {
        let mut history = open().expect("history");
        choose(&mut history, Choice::Off, None);
        let id = ask(&mut history, &action);
        assert!(approve(&mut history, &id).is_ok(), "approving");
    }
    let before_spend = std::fs::read(&file).expect("snapshot");
    let mark_before = std::fs::read(&anchor_path).expect("mark");
    {
        let mut history = open().expect("history");
        assert!(matches!(call(&mut history, Call::Spend { action: action.clone(), by: None }), Ok(Answer::Spent { spent: true, .. })), "spending");
    }
    match tamper {
        Tamper::Untouched => {}
        Tamper::CutTail => {
            let text = std::fs::read_to_string(&file).expect("history");
            let lines: Vec<&str> = text.lines().collect();
            std::fs::write(&file, format!("{}\n", lines[..lines.len() - 1].join("\n"))).expect("cut");
        }
        Tamper::CopyBack => std::fs::write(&file, &before_spend).expect("copy back"),
        Tamper::Deleted => std::fs::remove_file(&file).expect("delete"),
        Tamper::Forged => {
            let mut text = std::fs::read_to_string(&file).expect("history");
            text.push_str("{\"prev\":\"00\",\"event\":{\"approve\":{\"id\":\"x\",\"expires\":9999999,\"proof\":null,\"at\":1}}}\n");
            std::fs::write(&file, text).expect("forge");
        }
        Tamper::Crash => std::fs::write(&anchor_path, &mark_before).expect("crash before the mark moved"),
    }
    let (opened, spent_again) = match open() {
        Ok(mut history) => (true, matches!(call(&mut history, Call::Spend { action: action.clone(), by: None }), Ok(Answer::Spent { spent: true, .. }))),
        Err(_) => (false, false),
    };
    std::fs::remove_dir_all(&base).expect("remove the probe's folder");
    format!("    Rollback.RollbackRow{{{}, {}, {}}}", tamper_term(tamper), bool_term(opened), bool_term(spent_again))
}

fn main() {
    save("GrantsFacts.bend", "import ./Grants.bend as Grants", &[
        write("Grants", "Every grant state met by every event, and what garm did.", "grant_rows", "GrantRow", &grant_rows()),
    ]);
    let human = Human::new();
    let other = Human::new();
    save("SigningFacts.bend", "import ./Signing.bend as Signing", &[
        write("Signing", "Every step of setting the signer, what garm answered, and whether the choice changed.", "signing_rows", "SigningRow", &signing_rows(&human, &other)),
        write("Signing", "Every holder with every approval, and whether garm admitted it.", "admit_rows", "AdmitRow", &admit_rows(&human)),
        write("Signing", "Every holder, and whether garm took a plain approval.", "plain_rows", "PlainRow", &plain_rows(&human)),
        write("Signing", "An approval of one action, asked of the same action or another, by admission or spending.", "bind_rows", "BindRow", &bind_rows()),
    ]);
    let tampers = [Tamper::Untouched, Tamper::CutTail, Tamper::CopyBack, Tamper::Deleted, Tamper::Forged, Tamper::Crash];
    save("RollbackFacts.bend", "import ./Rollback.bend as Rollback", &[
        write("Rollback", "An anchored history with an approval spent, tampered with each way, and what garm did.", "rollback_rows", "RollbackRow", &tampers.map(rollback_row)),
    ]);
}
