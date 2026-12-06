//! The crypto boundary. An enrolled key is the public half of the human's hardware key; a signature
//! is the human's only when it is valid under one, over the exact bytes orch-guard asked to be
//! signed. Everything past this point is consent.rs, held to the model.

use base64::{engine::general_purpose::STANDARD, Engine};
use serde::{Deserialize, Serialize};
use sha2::{Digest as _, Sha256};

use crate::consent::{Digest, KeyMatch, Nonce, Presented};

/// What a signer's key signs with.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum Algorithm {
    /// Windows Hello: RSA-2048, PKCS#1 v1.5 over SHA-256.
    RsaPkcs1Sha256,
    /// Secure Enclave, TPM2, FIDO2: ECDSA P-256 over SHA-256, DER signatures.
    EcdsaP256Sha256,
}

/// The public half of an enrolled hardware key, and what using it proves.
#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct EnrolledKey {
    /// The signer that made it, as `Signer::name` gives it.
    pub signer: String,
    pub algorithm: Algorithm,
    /// The SubjectPublicKeyInfo DER, base64.
    pub public_key: String,
    /// Whether every signature the key makes needs the user verified: a face, fingerprint or PIN.
    /// Windows Hello and a Touch ID key always do; a key that reports it per signature does not.
    pub always_verified: bool,
}

#[derive(Debug)]
pub enum KeyError {
    Encoding(base64::DecodeError),
    PublicKey(String),
}

impl std::fmt::Display for KeyError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            KeyError::Encoding(e) => write!(f, "the enrolled key is not base64: {e}"),
            KeyError::PublicKey(e) => write!(f, "the enrolled key is not a public key: {e}"),
        }
    }
}

impl std::error::Error for KeyError {}

/// What orch-guard prefixes to every message it asks a signer to sign, so a signature made for
/// anything else never reads as a consent.
const MESSAGE_TAG: &[u8] = b"orch-guard consent\0";

/// The exact bytes a signer signs for one challenge: the tag, the nonce, the action digest.
pub fn message(nonce: &Nonce, digest: &Digest) -> Vec<u8> {
    [MESSAGE_TAG, nonce.as_slice(), digest.as_slice()].concat()
}

/// An action as orch writes it canonically: the kind, then its params as `[name, value]` pairs
/// sorted by name, as compact JSON. orchd's digest covers these bytes; so does the human's signature.
pub fn canonical_action(kind: &str, params: &std::collections::BTreeMap<String, String>) -> String {
    let fields: Vec<(&str, &str)> = params.iter().map(|(name, value)| (name.as_str(), value.as_str())).collect();
    serde_json::to_string(&(kind, fields)).unwrap_or_default()
}

/// The digest of one action, from its canonical bytes.
pub fn action_digest(action: &[u8]) -> Digest {
    Sha256::digest(action).into()
}

impl EnrolledKey {
    /// Whether `signature` is valid under this key over `message`.
    pub fn verifies(&self, message: &[u8], signature: &[u8]) -> Result<bool, KeyError> {
        let der = STANDARD.decode(&self.public_key).map_err(KeyError::Encoding)?;
        match self.algorithm {
            Algorithm::RsaPkcs1Sha256 => {
                use rsa::pkcs8::DecodePublicKey;
                let key = rsa::RsaPublicKey::from_public_key_der(&der).map_err(|e| KeyError::PublicKey(e.to_string()))?;
                let hashed = Sha256::digest(message);
                Ok(key.verify(rsa::Pkcs1v15Sign::new::<Sha256>(), &hashed, signature).is_ok())
            }
            Algorithm::EcdsaP256Sha256 => {
                use p256::ecdsa::signature::Verifier;
                use p256::pkcs8::DecodePublicKey;
                let key = p256::ecdsa::VerifyingKey::from_public_key_der(&der).map_err(|e| KeyError::PublicKey(e.to_string()))?;
                let Ok(signature) = p256::ecdsa::Signature::from_der(signature) else { return Ok(false) };
                Ok(key.verify(message, &signature).is_ok())
            }
        }
    }
}

/// Decode a signature into what consent.rs judges. The envelope names the nonce and action digest
/// it claims to cover; the key is the human's only when the signature is valid under an enrolled
/// key over exactly those. A signature over any other bytes is valid under no enrolled key.
pub fn present(enrolled: &[EnrolledKey], nonce: Nonce, digest: Digest, signature: &[u8]) -> Result<Presented, KeyError> {
    let bytes = message(&nonce, &digest);
    for key in enrolled {
        if key.verifies(&bytes, signature)? {
            return Ok(Presented { key: KeyMatch::Human, nonce, digest, verified: key.always_verified });
        }
    }
    Ok(Presented { key: KeyMatch::Other, nonce, digest, verified: false })
}
