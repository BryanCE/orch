//! `orch-guard verify`, run as orchd runs it: the question on stdin, the verdict on stdout, against
//! a key enrolled in a throwaway orch-guard folder.

use std::collections::BTreeMap;
use std::io::Write;
use std::process::{Command, Stdio};

use base64::{engine::general_purpose::STANDARD, Engine};
use orch_guard::keys::{action_digest, canonical_action, message, Algorithm, EnrolledKey};
use p256::ecdsa::signature::Signer;
use p256::pkcs8::EncodePublicKey;
use serde_json::{json, Value};

/// The bytes orch's `canonicalAction` writes for this action; test/grant-canonical.test.ts pins
/// the TypeScript side to the same string.
const CANONICAL: &str = r#"["command.run",[["command","ssh host \"a\"\nb"],["cwd","/repo"]]]"#;

fn action() -> BTreeMap<String, String> {
    BTreeMap::from([("cwd".to_owned(), "/repo".to_owned()), ("command".to_owned(), "ssh host \"a\"\nb".to_owned())])
}

#[test]
fn the_canonical_action_matches_orchs() {
    assert_eq!(canonical_action("command.run", &action()), CANONICAL);
}

struct Guard {
    dir: std::path::PathBuf,
    key: p256::ecdsa::SigningKey,
}

impl Guard {
    fn new(name: &str) -> Guard {
        let dir = std::env::temp_dir().join(format!("orch-guard-verify-{name}-{}", std::process::id()));
        std::fs::create_dir_all(&dir).expect("a temp dir");
        let key = p256::ecdsa::SigningKey::random(&mut rand::thread_rng());
        let der = key.verifying_key().to_public_key_der().expect("a public key");
        let enrolled = EnrolledKey { signer: "test".into(), algorithm: Algorithm::EcdsaP256Sha256, public_key: STANDARD.encode(der.as_bytes()), always_verified: true };
        std::fs::write(dir.join("key.json"), serde_json::to_string(&enrolled).expect("json")).expect("written");
        Guard { dir, key }
    }

    fn sign(&self, nonce: &[u8; 32], digest: &[u8; 32]) -> String {
        let signature: p256::ecdsa::Signature = self.key.sign(&message(nonce, digest));
        hex::encode(signature.to_der().as_bytes())
    }

    fn ask(&self, question: Value) -> Value {
        let mut child = Command::new(env!("CARGO_BIN_EXE_orch-guard"))
            .arg("verify")
            .env("ORCH_GUARD_DIR", &self.dir)
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .spawn()
            .expect("orch-guard runs");
        child.stdin.take().expect("stdin").write_all(question.to_string().as_bytes()).expect("asked");
        let output = child.wait_with_output().expect("answered");
        assert!(output.status.success(), "orch-guard verify failed");
        serde_json::from_slice(&output.stdout).expect("a JSON verdict")
    }
}

impl Drop for Guard {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.dir);
    }
}

#[test]
fn verify_answers_orchds_questions() {
    let guard = Guard::new("answers");
    let digest = action_digest(CANONICAL.as_bytes());
    let nonce = [7u8; 32];
    let signature = guard.sign(&nonce, &digest);
    let challenge = json!({ "nonce": hex::encode(nonce), "digest": hex::encode(digest), "expires": 2_000 });
    let question = |challenge: Value, spent: bool, now: u64, signature: &str| {
        json!({ "challenge": challenge, "nonce": hex::encode(nonce), "digest": hex::encode(digest), "signature": signature, "spent": spent, "now": now })
    };
    assert_eq!(guard.ask(question(challenge.clone(), false, 1_000, &signature)), json!({ "consented": hex::encode(digest) }));
    assert_eq!(guard.ask(question(challenge.clone(), true, 1_000, &signature)), json!({ "refused": "replay" }));
    assert_eq!(guard.ask(question(challenge.clone(), false, 2_000, &signature)), json!({ "refused": "expired" }));
    assert_eq!(guard.ask(question(Value::Null, false, 1_000, &signature)), json!({ "refused": "unissued" }));
    let forged = Guard::new("forger").sign(&nonce, &digest);
    assert_eq!(guard.ask(question(challenge, false, 1_000, &forged)), json!({ "refused": "other-key" }));
}
