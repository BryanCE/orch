//! orch-guard's own PIN: the signer every machine has with no setup. orch-guard makes a P-256 key
//! and keeps its secret half sealed with ChaCha20-Poly1305 under a key Argon2id derives from the
//! human's PIN. An agent that runs `orch-guard sign` meets the same PIN prompt and cannot answer it.

use std::path::PathBuf;

use argon2::{Algorithm as Argon2Algorithm, Argon2, Params, Version};
use base64::{engine::general_purpose::STANDARD, Engine};
use chacha20poly1305::aead::{Aead, KeyInit, Payload};
use chacha20poly1305::ChaCha20Poly1305;
use p256::ecdsa::signature::Signer as _;
use p256::ecdsa::{Signature, SigningKey};
use p256::pkcs8::EncodePublicKey;
use serde::{Deserialize, Serialize};

use crate::keys::{Algorithm, EnrolledKey};
use crate::signer::{Signer, SignerError};

/// Reads the PIN from the human, given the prompt to show.
pub type PinSource = Box<dyn Fn(&str) -> std::io::Result<String>>;

/// The PIN from the terminal orch-guard runs in, without echo.
pub fn terminal_pin() -> PinSource {
    Box::new(|prompt| rpassword::prompt_password(prompt))
}

/// Binds a sealed key to this use, so its ciphertext means nothing anywhere else.
const SEAL_CONTEXT: &[u8] = b"orch-guard pin key\0";

/// The sealed key file. Argon2's cost is stored with it, so a key keeps opening as the default
/// cost changes.
#[derive(Serialize, Deserialize)]
struct Sealed {
    public_key: String,
    memory_kib: u32,
    iterations: u32,
    lanes: u32,
    salt: String,
    nonce: String,
    sealed: String,
}

pub struct PinSigner {
    secret: PathBuf,
    pin: PinSource,
}

impl PinSigner {
    pub fn new(secret: PathBuf, pin: PinSource) -> Self {
        PinSigner { secret, pin }
    }

    fn ask(&self, prompt: &str) -> Result<String, SignerError> {
        let pin = (self.pin)(prompt).map_err(|e| SignerError::Failed(format!("cannot read the PIN: {e}")))?;
        if pin.is_empty() {
            return Err(SignerError::NoPin);
        }
        Ok(pin)
    }
}

fn random<const N: usize>() -> Result<[u8; N], SignerError> {
    let mut bytes = [0u8; N];
    getrandom::fill(&mut bytes).map_err(|e| SignerError::Failed(format!("no randomness: {e}")))?;
    Ok(bytes)
}

fn unbase64(field: &str, value: &str) -> Result<Vec<u8>, SignerError> {
    STANDARD.decode(value).map_err(|e| SignerError::Failed(format!("the key file's {field} is not base64: {e}")))
}

fn cipher(pin: &str, salt: &[u8], params: Params) -> Result<ChaCha20Poly1305, SignerError> {
    let mut key = [0u8; 32];
    Argon2::new(Argon2Algorithm::Argon2id, Version::V0x13, params)
        .hash_password_into(pin.as_bytes(), salt, &mut key)
        .map_err(|e| SignerError::Failed(format!("cannot derive the key: {e}")))?;
    Ok(ChaCha20Poly1305::new(&key.into()))
}

fn new_signing_key() -> Result<SigningKey, SignerError> {
    loop {
        // Almost every 32 random bytes are a valid scalar; the loop takes the rare one that is not.
        if let Ok(key) = SigningKey::from_bytes(&random::<32>()?.into()) {
            return Ok(key);
        }
    }
}

fn write_private(path: &PathBuf, text: &str) -> std::io::Result<()> {
    use std::io::Write;
    let mut options = std::fs::OpenOptions::new();
    options.write(true).create(true).truncate(true);
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        options.mode(0o600);
    }
    options.open(path)?.write_all(text.as_bytes())
}

impl Signer for PinSigner {
    fn name(&self) -> &'static str {
        "pin"
    }

    fn enroll(&self) -> Result<EnrolledKey, SignerError> {
        let pin = self.ask("Choose an orch-guard PIN: ")?;
        if self.ask("Type it again: ")? != pin {
            return Err(SignerError::Failed("the PINs differ".into()));
        }
        let key = new_signing_key()?;
        let params = Params::default();
        let salt = random::<16>()?;
        let nonce = random::<12>()?;
        let sealed = cipher(&pin, &salt, params.clone())?
            .encrypt(&nonce.into(), Payload { msg: &key.to_bytes()[..], aad: SEAL_CONTEXT })
            .map_err(|_| SignerError::Failed("cannot seal the key".into()))?;
        let public = key.verifying_key().to_public_key_der().map_err(|e| SignerError::Failed(e.to_string()))?;
        let public_key = STANDARD.encode(public.as_bytes());
        let file = Sealed {
            public_key: public_key.clone(),
            memory_kib: params.m_cost(),
            iterations: params.t_cost(),
            lanes: params.p_cost(),
            salt: STANDARD.encode(salt),
            nonce: STANDARD.encode(nonce),
            sealed: STANDARD.encode(sealed),
        };
        let text = serde_json::to_string_pretty(&file).map_err(|e| SignerError::Failed(e.to_string()))?;
        if let Some(dir) = self.secret.parent() {
            std::fs::create_dir_all(dir).map_err(|e| SignerError::Failed(format!("cannot make {}: {e}", dir.display())))?;
        }
        write_private(&self.secret, &text).map_err(|e| SignerError::Failed(format!("cannot write {}: {e}", self.secret.display())))?;
        Ok(EnrolledKey { signer: self.name().into(), algorithm: Algorithm::EcdsaP256Sha256, public_key, always_verified: true })
    }

    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError> {
        let text = std::fs::read_to_string(&self.secret).map_err(|e| {
            SignerError::Unavailable(format!("no PIN key at {}: {e}. Set the pin signer in orch settings", self.secret.display()))
        })?;
        let file: Sealed = serde_json::from_str(&text).map_err(|e| SignerError::Failed(format!("{} is not a PIN key: {e}", self.secret.display())))?;
        let params = Params::new(file.memory_kib, file.iterations, file.lanes, None).map_err(|e| SignerError::Failed(e.to_string()))?;
        let nonce: [u8; 12] = unbase64("nonce", &file.nonce)?.try_into().map_err(|_| SignerError::Failed("the key file's nonce is not 12 bytes".into()))?;
        let pin = self.ask("orch-guard PIN: ")?;
        let secret = cipher(&pin, &unbase64("salt", &file.salt)?, params)?
            .decrypt(&nonce.into(), Payload { msg: &unbase64("sealed", &file.sealed)?, aad: SEAL_CONTEXT })
            .map_err(|_| SignerError::Failed("the PIN is wrong".into()))?;
        let key = SigningKey::from_slice(&secret).map_err(|e| SignerError::Failed(format!("the sealed key is not a P-256 key: {e}")))?;
        let signature: Signature = key.sign(message);
        Ok(signature.to_der().as_bytes().to_vec())
    }

    fn forget(&self) -> Result<(), SignerError> {
        std::fs::remove_file(&self.secret).map_err(|e| SignerError::Failed(format!("cannot delete {}: {e}", self.secret.display())))
    }
}
