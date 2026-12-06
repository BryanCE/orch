//! A P-256 key inside the TPM, through Windows' Platform Crypto Provider. The TPM signs only with
//! the PIN set at enrollment, and its dictionary-attack lockout stops a guesser after a few wrong
//! PINs, so an agent fumbling at the key gets locked out and the human notices. Needs no Windows
//! Hello and no account password.

use p256::pkcs8::EncodePublicKey;
use sha2::{Digest as _, Sha256};
use windows::core::HSTRING;
use windows::Win32::Security::Cryptography::{
    NCryptCreatePersistedKey, NCryptDeleteKey, NCryptExportKey, NCryptFinalizeKey, NCryptFreeObject, NCryptOpenKey, NCryptOpenStorageProvider,
    NCryptSetProperty, NCryptSignHash, BCRYPT_ECCPUBLIC_BLOB, CERT_KEY_SPEC, MS_PLATFORM_CRYPTO_PROVIDER, NCRYPT_ALLOW_SIGNING_FLAG,
    NCRYPT_ECDSA_P256_ALGORITHM, NCRYPT_FLAGS, NCRYPT_HANDLE, NCRYPT_KEY_HANDLE, NCRYPT_KEY_USAGE_PROPERTY, NCRYPT_OVERWRITE_KEY_FLAG,
    NCRYPT_PIN_PROPERTY, NCRYPT_PROV_HANDLE, NCRYPT_SILENT_FLAG,
};

use crate::keys::{Algorithm, EnrolledKey};
use crate::pin::PinSource;
use crate::signer::{Signer, SignerError};

/// The TPM's answers to a wrong PIN (the provider reports it as NTE_PERM), and to too many of them.
const WRONG_PIN: i32 = 0x8009_0010_u32 as i32;
const TPM_AUTH_FAIL: i32 = 0x8028_008E_u32 as i32;
const TPM_LOCKOUT: i32 = 0x8028_0921_u32 as i32;

fn failed(e: windows::core::Error) -> SignerError {
    match e.code().0 {
        WRONG_PIN | TPM_AUTH_FAIL => SignerError::Failed("the PIN is wrong".into()),
        TPM_LOCKOUT => SignerError::Failed("the TPM is locked out after too many wrong PINs. If you did not type them, something else tried your key".into()),
        _ => SignerError::Failed(format!("the TPM refused: {} ({:#010x})", e.message(), e.code().0)),
    }
}

struct Provider(NCRYPT_PROV_HANDLE);

impl Drop for Provider {
    fn drop(&mut self) {
        let _ = unsafe { NCryptFreeObject(NCRYPT_HANDLE(self.0 .0)) };
    }
}

struct Key(NCRYPT_KEY_HANDLE);

impl Drop for Key {
    fn drop(&mut self) {
        let _ = unsafe { NCryptFreeObject(NCRYPT_HANDLE(self.0 .0)) };
    }
}

fn provider() -> Result<Provider, SignerError> {
    let mut handle = NCRYPT_PROV_HANDLE::default();
    unsafe { NCryptOpenStorageProvider(&mut handle, MS_PLATFORM_CRYPTO_PROVIDER, 0) }
        .map_err(|e| SignerError::Unavailable(format!("no TPM: {}", e.message())))?;
    Ok(Provider(handle))
}

/// A PIN as NCrypt takes it: UTF-16LE with its terminating zero.
fn pin_bytes(pin: &str) -> Vec<u8> {
    pin.encode_utf16().chain([0]).flat_map(u16::to_le_bytes).collect()
}

pub struct TpmSigner {
    name: HSTRING,
    pin: PinSource,
}

impl TpmSigner {
    pub fn new(key_name: &str, pin: PinSource) -> Self {
        TpmSigner { name: HSTRING::from(key_name), pin }
    }

    fn ask(&self, prompt: &str) -> Result<String, SignerError> {
        let pin = (self.pin)(prompt).map_err(|e| SignerError::Failed(format!("cannot read the PIN: {e}")))?;
        if pin.is_empty() {
            return Err(SignerError::NoPin);
        }
        Ok(pin)
    }

    fn open(&self, provider: &Provider) -> Result<Key, SignerError> {
        let mut handle = NCRYPT_KEY_HANDLE::default();
        unsafe { NCryptOpenKey(provider.0, &mut handle, &self.name, CERT_KEY_SPEC(0), NCRYPT_SILENT_FLAG) }
            .map_err(|_| SignerError::Unavailable("no orch-guard key in the TPM: run `orch-guard setup --signer tpm`".into()))?;
        Ok(Key(handle))
    }
}

/// The SubjectPublicKeyInfo DER of a key exported as a BCRYPT_ECCPUBLIC_BLOB: an 8-byte header, X, Y.
fn public_key_der(blob: &[u8]) -> Result<Vec<u8>, SignerError> {
    let point = blob.get(8..).ok_or_else(|| SignerError::Failed("the TPM sent a short public key".into()))?;
    let sec1 = [&[0x04], point].concat();
    let key = p256::ecdsa::VerifyingKey::from_sec1_bytes(&sec1).map_err(|e| SignerError::Failed(format!("the TPM's public key is not P-256: {e}")))?;
    Ok(key.to_public_key_der().map_err(|e| SignerError::Failed(e.to_string()))?.as_bytes().to_vec())
}

impl Signer for TpmSigner {
    fn name(&self) -> &'static str {
        "tpm"
    }

    fn enroll(&self) -> Result<EnrolledKey, SignerError> {
        let pin = self.ask("Choose a PIN for the TPM key: ")?;
        if self.ask("Type it again: ")? != pin {
            return Err(SignerError::Failed("the PINs differ".into()));
        }
        let provider = provider()?;
        let mut handle = NCRYPT_KEY_HANDLE::default();
        unsafe { NCryptCreatePersistedKey(provider.0, &mut handle, NCRYPT_ECDSA_P256_ALGORITHM, &self.name, CERT_KEY_SPEC(0), NCRYPT_OVERWRITE_KEY_FLAG) }
            .map_err(failed)?;
        let key = Key(handle);
        let object = NCRYPT_HANDLE(key.0 .0);
        unsafe { NCryptSetProperty(object, NCRYPT_KEY_USAGE_PROPERTY, &NCRYPT_ALLOW_SIGNING_FLAG.to_le_bytes(), NCRYPT_SILENT_FLAG) }.map_err(failed)?;
        unsafe { NCryptSetProperty(object, NCRYPT_PIN_PROPERTY, &pin_bytes(&pin), NCRYPT_SILENT_FLAG) }.map_err(failed)?;
        unsafe { NCryptFinalizeKey(key.0, NCRYPT_SILENT_FLAG) }.map_err(failed)?;
        let mut size = 0u32;
        unsafe { NCryptExportKey(key.0, None, BCRYPT_ECCPUBLIC_BLOB, None, None, &mut size, NCRYPT_FLAGS(0)) }.map_err(failed)?;
        let mut blob = vec![0u8; size as usize];
        unsafe { NCryptExportKey(key.0, None, BCRYPT_ECCPUBLIC_BLOB, None, Some(&mut blob), &mut size, NCRYPT_FLAGS(0)) }.map_err(failed)?;
        blob.truncate(size as usize);
        let public_key = base64::Engine::encode(&base64::engine::general_purpose::STANDARD, public_key_der(&blob)?);
        Ok(EnrolledKey { signer: self.name().into(), algorithm: Algorithm::EcdsaP256Sha256, public_key, always_verified: true })
    }

    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError> {
        let provider = provider()?;
        let key = self.open(&provider)?;
        let pin = self.ask("orch-guard PIN: ")?;
        unsafe { NCryptSetProperty(NCRYPT_HANDLE(key.0 .0), NCRYPT_PIN_PROPERTY, &pin_bytes(&pin), NCRYPT_SILENT_FLAG) }.map_err(failed)?;
        let hash = Sha256::digest(message);
        let mut raw = [0u8; 64];
        let mut size = 0u32;
        unsafe { NCryptSignHash(key.0, None, &hash, Some(&mut raw), &mut size, NCRYPT_SILENT_FLAG) }.map_err(failed)?;
        let signature = p256::ecdsa::Signature::from_slice(&raw[..size as usize]).map_err(|e| SignerError::Failed(format!("the TPM's signature is not P-256: {e}")))?;
        Ok(signature.to_der().as_bytes().to_vec())
    }

    fn forget(&self) -> Result<(), SignerError> {
        let provider = provider()?;
        let key = self.open(&provider)?;
        let handle = key.0;
        // NCryptDeleteKey frees the handle itself.
        std::mem::forget(key);
        unsafe { NCryptDeleteKey(handle, 0) }.map_err(failed)
    }
}
