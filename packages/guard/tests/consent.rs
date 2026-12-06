//! The crypto boundary and the ledger, with real keys of each algorithm a signer makes. The
//! decision itself is held to the model by laws/VerifierLaws.bend; these check what reaches it.

use base64::{engine::general_purpose::STANDARD, Engine};
use orch_guard::consent::{Refusal, Verdict};
use orch_guard::keys::{action_digest, message, present, Algorithm, EnrolledKey};
use orch_guard::ledger::Ledger;
use sha2::{Digest as _, Sha256};

const NOW: u64 = 1_000;
const TTL: u64 = 60_000;

struct RsaHuman(&'static rsa::RsaPrivateKey);

/// Two RSA keys, made once: making one is the slow part of every test here.
static RSA_KEYS: std::sync::OnceLock<[rsa::RsaPrivateKey; 2]> = std::sync::OnceLock::new();

fn rsa_key(index: usize) -> &'static rsa::RsaPrivateKey {
    &RSA_KEYS.get_or_init(|| [0, 1].map(|_| rsa::RsaPrivateKey::new(&mut rand::thread_rng(), 2048).expect("an RSA key")))[index]
}

impl RsaHuman {
    fn new() -> Self {
        RsaHuman(rsa_key(0))
    }

    fn other() -> Self {
        RsaHuman(rsa_key(1))
    }

    fn enrolled(&self) -> EnrolledKey {
        use rsa::pkcs8::EncodePublicKey;
        let der = self.0.to_public_key().to_public_key_der().expect("a DER public key");
        EnrolledKey { signer: "test".into(), algorithm: Algorithm::RsaPkcs1Sha256, public_key: STANDARD.encode(der.as_bytes()), always_verified: true }
    }

    fn sign(&self, bytes: &[u8]) -> Vec<u8> {
        self.0.sign(rsa::Pkcs1v15Sign::new::<Sha256>(), &Sha256::digest(bytes)).expect("a signature")
    }
}

struct EcHuman(p256::ecdsa::SigningKey);

impl EcHuman {
    fn new() -> Self {
        EcHuman(p256::ecdsa::SigningKey::random(&mut rand::thread_rng()))
    }

    fn enrolled(&self, always_verified: bool) -> EnrolledKey {
        use p256::pkcs8::EncodePublicKey;
        let der = self.0.verifying_key().to_public_key_der().expect("a DER public key");
        EnrolledKey { signer: "test".into(), algorithm: Algorithm::EcdsaP256Sha256, public_key: STANDARD.encode(der.as_bytes()), always_verified }
    }

    fn sign(&self, bytes: &[u8]) -> Vec<u8> {
        use p256::ecdsa::signature::Signer;
        let signature: p256::ecdsa::Signature = self.0.sign(bytes);
        signature.to_der().as_bytes().to_vec()
    }
}

#[test]
fn the_human_key_consents_once() {
    let human = RsaHuman::new();
    let enrolled = [human.enrolled()];
    let mut ledger = Ledger::default();
    let digest = action_digest(b"grant command.run rm -rf build");
    let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
    let signature = human.sign(&message(&challenge.nonce, &digest));
    let presented = present(&enrolled, challenge.nonce, digest, &signature).expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW + 1), Verdict::Consented(digest));
    assert_eq!(ledger.consume(&presented, NOW + 2), Verdict::Refused(Refusal::Replay));
}

#[test]
fn another_key_never_consents() {
    let human = RsaHuman::new();
    let agent = RsaHuman::other();
    let mut ledger = Ledger::default();
    let digest = action_digest(b"approve");
    let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
    let forged = agent.sign(&message(&challenge.nonce, &digest));
    let presented = present(&[human.enrolled()], challenge.nonce, digest, &forged).expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW + 1), Verdict::Refused(Refusal::OtherKey));
}

#[test]
fn a_signature_covers_only_its_action() {
    let human = RsaHuman::new();
    let enrolled = [human.enrolled()];
    let mut ledger = Ledger::default();
    let asked = action_digest(b"approve request 1");
    let other = action_digest(b"approve request 2");
    let challenge = ledger.issue(asked, NOW, TTL).expect("a challenge");
    // The human's signature over the other action, with this challenge's nonce.
    let signature = human.sign(&message(&challenge.nonce, &other));
    let as_claimed = present(&enrolled, challenge.nonce, other, &signature).expect("decoded");
    assert_eq!(ledger.consume(&as_claimed, NOW + 1), Verdict::Refused(Refusal::OtherAction));
    // Claimed as this challenge's action, it is valid under no enrolled key.
    let as_asked = present(&enrolled, challenge.nonce, asked, &signature).expect("decoded");
    assert_eq!(ledger.consume(&as_asked, NOW + 1), Verdict::Refused(Refusal::OtherKey));
}

#[test]
fn a_challenge_nobody_issued_never_consents() {
    let human = RsaHuman::new();
    let mut ledger = Ledger::default();
    let digest = action_digest(b"approve");
    let nonce = [9u8; 32];
    let signature = human.sign(&message(&nonce, &digest));
    let presented = present(&[human.enrolled()], nonce, digest, &signature).expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW), Verdict::Refused(Refusal::Unissued));
}

#[test]
fn a_late_signature_is_expired() {
    let human = RsaHuman::new();
    let mut ledger = Ledger::default();
    let digest = action_digest(b"approve");
    let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
    let signature = human.sign(&message(&challenge.nonce, &digest));
    let presented = present(&[human.enrolled()], challenge.nonce, digest, &signature).expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW + TTL), Verdict::Refused(Refusal::Expired));
}

#[test]
fn an_ecdsa_key_consents_only_when_it_verifies_the_user() {
    let human = EcHuman::new();
    let digest = action_digest(b"approve");
    for (always_verified, want) in [(true, Verdict::Consented(digest)), (false, Verdict::Refused(Refusal::Unverified))] {
        let mut ledger = Ledger::default();
        let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
        let signature = human.sign(&message(&challenge.nonce, &digest));
        let presented = present(&[human.enrolled(always_verified)], challenge.nonce, digest, &signature).expect("decoded");
        assert_eq!(ledger.consume(&presented, NOW + 1), want);
    }
}

#[test]
fn garbage_is_no_signature() {
    let human = EcHuman::new();
    let mut ledger = Ledger::default();
    let digest = action_digest(b"approve");
    let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
    let presented = present(&[human.enrolled(true), RsaHuman::other().enrolled()], challenge.nonce, digest, b"not a signature").expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW + 1), Verdict::Refused(Refusal::OtherKey));
}

fn pin_signer(secret: &std::path::Path, pin: &'static str) -> orch_guard::pin::PinSigner {
    orch_guard::pin::PinSigner::new(secret.to_path_buf(), Box::new(move |_| Ok(pin.to_owned())))
}

#[test]
fn the_pin_key_consents_only_with_its_pin() {
    use orch_guard::signer::Signer;
    let dir = std::env::temp_dir().join(format!("orch-guard-pin-{}", std::process::id()));
    std::fs::create_dir_all(&dir).expect("a temp dir");
    let secret = dir.join("pin-key.json");
    let enrolled = pin_signer(&secret, "2468").enroll().expect("enrolled");
    let mut ledger = Ledger::default();
    let digest = action_digest(b"approve");
    let challenge = ledger.issue(digest, NOW, TTL).expect("a challenge");
    let bytes = message(&challenge.nonce, &digest);
    assert!(pin_signer(&secret, "1357").sign(&bytes).is_err(), "a wrong PIN signs nothing");
    let signature = pin_signer(&secret, "2468").sign(&bytes).expect("signed");
    let presented = present(std::slice::from_ref(&enrolled), challenge.nonce, digest, &signature).expect("decoded");
    assert_eq!(ledger.consume(&presented, NOW + 1), Verdict::Consented(digest));
    pin_signer(&secret, "2468").forget().expect("forgotten");
    assert!(pin_signer(&secret, "2468").sign(&bytes).is_err(), "a forgotten key signs nothing");
    std::fs::remove_dir_all(&dir).expect("removed");
}
