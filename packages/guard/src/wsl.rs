//! The TPM and Windows Hello from WSL: orch-guard's Windows build, run over WSL interop, holds the
//! key. This side asks for the PIN in the terminal, carries it and the message there, and the
//! signature back.

use std::io::Write;
use std::path::PathBuf;
use std::process::{Command, Stdio};

use crate::config::SignerKind;
use crate::keys::EnrolledKey;
use crate::pin::PinSource;
use crate::signer::{Signer, SignerError};

/// Whether this Linux runs under WSL with interop on, so it can start Windows programs.
pub fn has_interop() -> bool {
    std::env::var_os("WSL_INTEROP").is_some() || std::path::Path::new("/proc/sys/fs/binfmt_misc/WSLInterop").exists()
}

pub struct WslSigner {
    /// orch-guard's Windows build, as a path WSL can run.
    exe: PathBuf,
    kind: SignerKind,
    key_name: String,
    /// The PIN, for a signer that takes one.
    pin: Option<PinSource>,
}

impl WslSigner {
    pub fn new(exe: PathBuf, kind: SignerKind, key_name: &str, pin: Option<PinSource>) -> Self {
        WslSigner { exe, kind, key_name: key_name.to_owned(), pin }
    }

    fn ask(&self, prompt: &str) -> Result<Option<String>, SignerError> {
        let Some(pin) = &self.pin else { return Ok(None) };
        let pin = pin(prompt).map_err(|e| SignerError::Failed(format!("cannot read the PIN: {e}")))?;
        if pin.is_empty() {
            return Err(SignerError::NoPin);
        }
        Ok(Some(pin))
    }

    /// Run the Windows build's plumbing verb, with the PIN (when there is one) as the first line of
    /// its stdin and `input` after it, and return its stdout.
    fn run(&self, verb: &str, pin: Option<String>, input: &str) -> Result<Vec<u8>, SignerError> {
        let kind = match self.kind {
            SignerKind::Tpm => "tpm",
            SignerKind::Hello => "hello",
            SignerKind::Pin => return Err(SignerError::Unavailable("the pin signer runs here, not through Windows".into())),
        };
        let mut args = vec![verb, "--signer", kind, "--key-name", &self.key_name];
        if pin.is_some() {
            args.push("--pin-stdin");
        }
        let mut child = Command::new(&self.exe)
            .args(&args)
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::inherit())
            .spawn()
            .map_err(|e| SignerError::Unavailable(format!("cannot run {}: {e}", self.exe.display())))?;
        if let Some(mut stdin) = child.stdin.take() {
            let text = match pin {
                Some(pin) => format!("{pin}\n{input}\n"),
                None => format!("{input}\n"),
            };
            stdin.write_all(text.as_bytes()).map_err(|e| SignerError::Failed(e.to_string()))?;
        }
        let output = child.wait_with_output().map_err(|e| SignerError::Failed(e.to_string()))?;
        match output.status.code() {
            Some(0) => Ok(output.stdout),
            Some(code) if code == crate::CANCELLED_EXIT => Err(SignerError::Cancelled),
            _ => Err(SignerError::Reported),
        }
    }
}

impl Signer for WslSigner {
    fn name(&self) -> &'static str {
        match self.kind {
            SignerKind::Tpm => "tpm",
            SignerKind::Hello => "windows-hello",
            SignerKind::Pin => "pin",
        }
    }

    fn enroll(&self) -> Result<EnrolledKey, SignerError> {
        let pin = self.ask("Choose a PIN: ")?;
        if let Some(first) = &pin
            && self.ask("Type it again: ")?.as_ref() != Some(first)
        {
            return Err(SignerError::Failed("the PINs differ".into()));
        }
        let out = self.run("key-enroll", pin, "")?;
        serde_json::from_slice(&out).map_err(|e| SignerError::Failed(format!("the Windows side sent no enrolled key: {e}")))
    }

    fn sign(&self, message: &[u8]) -> Result<Vec<u8>, SignerError> {
        let pin = self.ask("PIN: ")?;
        let out = self.run("key-sign", pin, &hex::encode(message))?;
        let text = String::from_utf8(out).map_err(|e| SignerError::Failed(e.to_string()))?;
        hex::decode(text.trim()).map_err(|e| SignerError::Failed(format!("the Windows side sent no signature: {e}")))
    }

    fn forget(&self) -> Result<(), SignerError> {
        self.run("key-forget", None, "").map(|_| ())
    }
}
