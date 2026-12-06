//! A signer holds the human's key in hardware and signs with it only after the OS has verified the
//! user. One interface for every platform; orch-guard picks the one the machine has.

use std::path::Path;

use crate::config::SignerKind;
use crate::keys::EnrolledKey;
use crate::pin::PinSource;

#[derive(Debug)]
pub enum SignerError {
    /// This machine has no such signer, or it is not set up.
    Unavailable(String),
    /// The human said no, or let the prompt lapse.
    Cancelled,
    /// The human pressed Enter at the PIN prompt without a PIN.
    NoPin,
    /// The other side of WSL interop refused and has printed its reason already.
    Reported,
    Failed(String),
}

impl std::fmt::Display for SignerError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            SignerError::Unavailable(why) => write!(f, "no signer: {why}"),
            SignerError::Cancelled => write!(f, "the human did not sign"),
            SignerError::NoPin => write!(f, "no PIN given"),
            SignerError::Reported => write!(f, "the Windows side refused"),
            SignerError::Failed(why) => write!(f, "signing failed: {why}"),
        }
    }
}

impl std::error::Error for SignerError {}

pub trait Signer {
    fn name(&self) -> &'static str;
    /// Make the human's key, verifying the user, and return its public half.
    fn enroll(&self) -> Result<EnrolledKey, SignerError>;
    /// Sign `message` with the human's key, verifying the user first.
    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError>;
    /// Delete the human's key from the signer.
    fn forget(&self) -> Result<(), SignerError>;
}

/// The signer `kind` names, with the PIN read from `pin` when it takes one. Under WSL the TPM and
/// Windows Hello are reached through orch-guard's Windows build at `windows_exe`.
pub fn signer(kind: SignerKind, key_name: &str, windows_exe: Option<&Path>, sealed: &Path, pin: PinSource) -> Result<Box<dyn Signer>, SignerError> {
    if kind == SignerKind::Pin {
        return Ok(Box::new(crate::pin::PinSigner::new(sealed.to_path_buf(), pin)));
    }
    windows_signer(kind, key_name, windows_exe, pin)
}

#[cfg(windows)]
fn windows_signer(kind: SignerKind, key_name: &str, _windows_exe: Option<&Path>, pin: PinSource) -> Result<Box<dyn Signer>, SignerError> {
    Ok(match kind {
        SignerKind::Hello => Box::new(crate::hello::HelloSigner::new(key_name)),
        _ => Box::new(crate::tpm::TpmSigner::new(key_name, pin)),
    })
}

#[cfg(not(windows))]
fn windows_signer(kind: SignerKind, key_name: &str, windows_exe: Option<&Path>, pin: PinSource) -> Result<Box<dyn Signer>, SignerError> {
    if !crate::wsl::has_interop() {
        return Err(SignerError::Unavailable("the TPM and Windows Hello signers need Windows, or WSL with interop, for now: use --signer pin".into()));
    }
    // orch-guard.exe sits beside orch-guard once installed; --windows-exe overrides it.
    let beside = std::env::current_exe().ok().map(|exe| exe.with_file_name("orch-guard.exe"));
    let Some(exe) = windows_exe.map(Path::to_path_buf).or(beside).filter(|exe| exe.exists()) else {
        return Err(SignerError::Unavailable("orch-guard.exe is not beside orch-guard: run `bun run install:guard`, or pass --windows-exe".into()));
    };
    let pin = (kind == SignerKind::Tpm).then_some(pin);
    Ok(Box::new(crate::wsl::WslSigner::new(exe, kind, key_name, pin)))
}
