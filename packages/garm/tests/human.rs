//! What a person and a tool do with garm on its own, through src/human.rs, on a real history.

use std::cell::Cell;
use std::collections::BTreeMap;
use std::path::PathBuf;
use std::rc::Rc;

use base64::{engine::general_purpose::STANDARD, Engine};
use garm::config::SignerKind;
use garm::grants::{mint_id, Action, Choice, Refused, Signing};
use garm::anchor::Keep;
use garm::history::History;
use garm::human::{self, Gate, Human, HumanError, Ttl};
use garm::keys::{Algorithm, EnrolledKey};
use garm::signer::{Signer, SignerError};
use p256::ecdsa::signature::Signer as _;
use p256::pkcs8::EncodePublicKey;

const TTL: Ttl = Ttl { approval_ms: 60_000, challenge_ms: 60_000 };
const NOW: u64 = 1_000;

/// A key the person holds: what a TPM or PIN signer would sign with.
struct Key(p256::ecdsa::SigningKey);

impl Key {
    fn new() -> Rc<Self> {
        Rc::new(Key(p256::ecdsa::SigningKey::random(&mut rand::thread_rng())))
    }

    fn enrolled(&self) -> EnrolledKey {
        let der = self.0.verifying_key().to_public_key_der().expect("public key");
        EnrolledKey { signer: "test".into(), algorithm: Algorithm::EcdsaP256Sha256, public_key: STANDARD.encode(der.as_bytes()), always_verified: true }
    }
}

struct KeySigner(Rc<Key>);

impl Signer for KeySigner {
    fn name(&self) -> &'static str { "test" }
    fn enroll(&self) -> Result<EnrolledKey, SignerError> { Ok(self.0.enrolled()) }
    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError> {
        let signature: p256::ecdsa::Signature = self.0 .0.sign(message);
        Ok(signature.to_der().as_bytes().to_vec())
    }
    fn forget(&self) -> Result<(), SignerError> { Ok(()) }
}

/// A person holding `key`, who answers `yes` when asked and counts what they were shown.
struct Person { key: Rc<Key>, yes: bool, shown: Cell<u32> }

impl Person {
    fn new(key: Rc<Key>, yes: bool) -> Self { Person { key, yes, shown: Cell::new(0) } }
}

impl Human for Person {
    fn signer(&self, _: SignerKind, _: &str) -> Result<Box<dyn Signer>, SignerError> { Ok(Box::new(KeySigner(self.key.clone()))) }
    fn show(&self, _: &Action) { self.shown.set(self.shown.get() + 1); }
    fn confirm(&self) -> Result<bool, String> { Ok(self.yes) }
}

/// A fresh history in its own folder, removed when dropped.
struct Fresh { dir: PathBuf, history: History }

impl Fresh {
    fn new() -> Self {
        let dir = std::env::temp_dir().join(format!("garm-human-{}", mint_id().expect("id")));
        let history = History::kept(&dir, Keep::at(&dir.join("keep")).expect("keep")).expect("history");
        Fresh { dir, history }
    }
}

impl Drop for Fresh {
    fn drop(&mut self) { let _ = std::fs::remove_dir_all(&self.dir); }
}

fn ssh(host: &str) -> Action {
    Action { kind: "shell.exec".into(), params: BTreeMap::from([("command".into(), format!("ssh {host}"))]) }
}

fn asked(gate: Gate) -> String {
    match gate { Gate::Asked { id, .. } => id, other => panic!("expected a request, got {other:?}") }
}

#[test]
fn nothing_chosen_gates_and_approves_nothing() {
    let mut f = Fresh::new();
    let person = Person::new(Key::new(), true);
    let id = asked(human::gate(&mut f.history, ssh("a"), Some("agent".into()), NOW).unwrap());
    assert!(matches!(human::approve(&mut f.history, &person, &id, TTL, NOW), Err(HumanError::Refused(Refused::NotChosen))));
    assert_eq!(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap(), Gate::Asked { id, new: false });
}

#[test]
fn with_signing_off_the_persons_yes_approves_once_and_no_approves_nothing() {
    let mut f = Fresh::new();
    let key = Key::new();
    human::choose(&mut f.history, &Person::new(key.clone(), true), Choice::Off, "k", TTL, NOW).unwrap();
    let id = asked(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap());
    assert!(matches!(human::approve(&mut f.history, &Person::new(key.clone(), false), &id, TTL, NOW), Err(HumanError::Declined)));
    assert!(matches!(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap(), Gate::Asked { new: false, .. }));
    let person = Person::new(key, true);
    human::approve(&mut f.history, &person, &id, TTL, NOW).unwrap();
    assert_eq!(person.shown.get(), 1, "the person saw the action before approving it");
    assert_eq!(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap(), Gate::Allowed { id });
    assert!(matches!(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap(), Gate::Asked { new: true, .. }));
}

#[test]
fn an_approval_covers_its_own_action_only() {
    let mut f = Fresh::new();
    let person = Person::new(Key::new(), true);
    human::choose(&mut f.history, &person, Choice::Off, "k", TTL, NOW).unwrap();
    let id = asked(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap());
    human::approve(&mut f.history, &person, &id, TTL, NOW).unwrap();
    assert!(matches!(human::gate(&mut f.history, ssh("b"), None, NOW).unwrap(), Gate::Asked { .. }));
}

#[test]
fn with_a_signer_its_signature_approves_and_the_test_passes() {
    let mut f = Fresh::new();
    let person = Person::new(Key::new(), false);
    let set = human::choose(&mut f.history, &person, Choice::Pin, "k", TTL, NOW).unwrap();
    assert!(matches!(set, Signing::Signer(_)));
    let id = asked(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap());
    human::approve(&mut f.history, &person, &id, TTL, NOW).unwrap();
    assert_eq!(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap(), Gate::Allowed { id });
    assert!(human::test(&mut f.history, &person, TTL, NOW).unwrap());
}

#[test]
fn another_key_cannot_approve_or_turn_the_signer_off() {
    let mut f = Fresh::new();
    let owner = Person::new(Key::new(), true);
    human::choose(&mut f.history, &owner, Choice::Pin, "k", TTL, NOW).unwrap();
    let intruder = Person::new(Key::new(), true);
    let id = asked(human::gate(&mut f.history, ssh("a"), None, NOW).unwrap());
    assert!(matches!(human::approve(&mut f.history, &intruder, &id, TTL, NOW), Err(HumanError::Refused(Refused::Consent(_)))));
    assert!(human::choose(&mut f.history, &intruder, Choice::Off, "k", TTL, NOW).is_err());
    assert!(matches!(human::signing(&f.history), Some(Signing::Signer(_))));
    human::choose(&mut f.history, &owner, Choice::Off, "k", TTL, NOW).unwrap();
    assert_eq!(human::signing(&f.history), Some(Signing::Off));
}

#[test]
fn a_signer_changes_to_a_new_key_with_the_old_ones_signature() {
    let mut f = Fresh::new();
    let old = Key::new();
    human::choose(&mut f.history, &Person::new(old.clone(), true), Choice::Pin, "k", TTL, NOW).unwrap();
    // The old key signs the change; the new key is the one enrolled.
    let new = Key::new();
    let signs_with_old_enrolls_new = SwapPerson { old, new: new.clone(), signed: Cell::new(false) };
    let set = human::choose(&mut f.history, &signs_with_old_enrolls_new, Choice::Tpm, "k", TTL, NOW).unwrap();
    match set { Signing::Signer(keyed) => assert_eq!(keyed.key, new.enrolled()), other => panic!("expected a signer, got {other:?}") }
}

/// Signs with the old key until it has signed once, then hands out the new key to enroll.
struct SwapPerson { old: Rc<Key>, new: Rc<Key>, signed: Cell<bool> }

impl Human for SwapPerson {
    fn signer(&self, _: SignerKind, _: &str) -> Result<Box<dyn Signer>, SignerError> {
        let key = if self.signed.get() { self.new.clone() } else { self.signed.set(true); self.old.clone() };
        Ok(Box::new(KeySigner(key)))
    }
    fn show(&self, _: &Action) {}
    fn confirm(&self) -> Result<bool, String> { Ok(false) }
}

#[test]
fn testing_needs_a_signer() {
    let mut f = Fresh::new();
    let person = Person::new(Key::new(), true);
    assert!(matches!(human::test(&mut f.history, &person, TTL, NOW), Err(HumanError::Refused(Refused::NotChosen))));
    human::choose(&mut f.history, &person, Choice::Off, "k", TTL, NOW).unwrap();
    assert!(matches!(human::test(&mut f.history, &person, TTL, NOW), Err(HumanError::Refused(Refused::SigningOff))));
}

#[test]
fn a_denied_request_is_never_approved_and_pending_lists_what_waits() {
    let mut f = Fresh::new();
    let person = Person::new(Key::new(), true);
    human::choose(&mut f.history, &person, Choice::Off, "k", TTL, NOW).unwrap();
    let a = asked(human::gate(&mut f.history, ssh("a"), Some("pi".into()), NOW).unwrap());
    let b = asked(human::gate(&mut f.history, ssh("b"), None, NOW).unwrap());
    let waiting: Vec<String> = human::pending(&mut f.history, NOW).unwrap().into_iter().map(|r| r.id).collect();
    assert_eq!(waiting.len(), 2);
    assert!(waiting.contains(&a) && waiting.contains(&b));
    human::deny(&mut f.history, &a, NOW).unwrap();
    assert!(human::approve(&mut f.history, &person, &a, TTL, NOW).is_err());
    assert_eq!(human::pending(&mut f.history, NOW).unwrap().into_iter().map(|r| r.id).collect::<Vec<_>>(), vec![b]);
}
