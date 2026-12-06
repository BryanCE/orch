//! Windows Hello: a TPM-backed RSA key the OS uses only after a face, fingerprint or Hello PIN.
//! Every Windows 10 and 11 machine has it; no extra hardware.

use base64::{engine::general_purpose::STANDARD, Engine};
use windows::core::{Array, HSTRING};
use windows::Security::Credentials::{KeyCredentialCreationOption, KeyCredentialManager, KeyCredentialStatus};
use windows::Security::Cryptography::Core::CryptographicPublicKeyBlobType;
use windows::Security::Cryptography::CryptographicBuffer;
use windows::Storage::Streams::IBuffer;

use crate::keys::{Algorithm, EnrolledKey};
use crate::signer::{Signer, SignerError};

pub struct HelloSigner {
    /// The name Windows keeps the key under, one per orch-guard account.
    account: HSTRING,
}

impl HelloSigner {
    pub fn new(account: &str) -> Self {
        HelloSigner { account: HSTRING::from(account) }
    }
}

fn failed(e: windows::core::Error) -> SignerError {
    SignerError::Failed(e.message())
}

fn refused(status: KeyCredentialStatus) -> Result<(), SignerError> {
    match status {
        KeyCredentialStatus::Success => Ok(()),
        KeyCredentialStatus::UserCanceled | KeyCredentialStatus::UserPrefersPassword => Err(SignerError::Cancelled),
        KeyCredentialStatus::NotFound => Err(SignerError::Unavailable("no Windows Hello key is enrolled for this account: run `orch-guard enroll`".into())),
        KeyCredentialStatus::SecurityDeviceLocked => Err(SignerError::Failed("the security device is locked".into())),
        other => Err(SignerError::Failed(format!("Windows Hello answered status {}", other.0))),
    }
}

fn bytes(buffer: &IBuffer) -> Result<Vec<u8>, SignerError> {
    let mut array = Array::<u8>::new();
    CryptographicBuffer::CopyToByteArray(buffer, &mut array).map_err(failed)?;
    Ok(array.to_vec())
}

impl Signer for HelloSigner {
    fn name(&self) -> &'static str {
        "windows-hello"
    }

    fn enroll(&self) -> Result<EnrolledKey, SignerError> {
        let supported = KeyCredentialManager::IsSupportedAsync().and_then(|op| op.join()).map_err(failed)?;
        if !supported {
            return Err(SignerError::Unavailable("Windows Hello is not set up: add a PIN, face or fingerprint in Settings > Accounts > Sign-in options".into()));
        }
        let result = KeyCredentialManager::RequestCreateAsync(&self.account, KeyCredentialCreationOption::ReplaceExisting)
            .and_then(|op| op.join())
            .map_err(failed)?;
        refused(result.Status().map_err(failed)?)?;
        let credential = result.Credential().map_err(failed)?;
        let public = credential.RetrievePublicKeyWithBlobType(CryptographicPublicKeyBlobType::X509SubjectPublicKeyInfo).map_err(failed)?;
        Ok(EnrolledKey {
            signer: self.name().into(),
            algorithm: Algorithm::RsaPkcs1Sha256,
            public_key: STANDARD.encode(bytes(&public)?),
            always_verified: true,
        })
    }

    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError> {
        let opened = KeyCredentialManager::OpenAsync(&self.account).and_then(|op| op.join()).map_err(failed)?;
        refused(opened.Status().map_err(failed)?)?;
        let credential = opened.Credential().map_err(failed)?;
        let data = CryptographicBuffer::CreateFromByteArray(message).map_err(failed)?;
        let signed = credential.RequestSignAsync(&data).and_then(|op| op.join()).map_err(failed)?;
        refused(signed.Status().map_err(failed)?)?;
        bytes(&signed.Result().map_err(failed)?)
    }

    fn forget(&self) -> Result<(), SignerError> {
        KeyCredentialManager::DeleteAsync(&self.account).and_then(|op| op.join()).map_err(failed)
    }
}
