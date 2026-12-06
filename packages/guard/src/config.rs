//! Which signer proves the human, and where the pin signer keeps its sealed key. orch decides the
//! signer and the key's name and holds the enrolled public key in its store; orch-guard keeps no
//! settings of its own.

use std::path::PathBuf;

use serde::{Deserialize, Serialize};

/// Which signer proves the human.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum SignerKind {
    /// A key in the TPM, used only with the human's PIN; the TPM locks out a guesser.
    Tpm,
    /// orch-guard's own PIN, with the key sealed in a file. Any OS, no TPM needed.
    Pin,
    /// Windows Hello, where it is set up.
    Hello,
}

impl SignerKind {
    pub fn parse(name: &str) -> Option<SignerKind> {
        match name {
            "tpm" => Some(SignerKind::Tpm),
            "pin" => Some(SignerKind::Pin),
            "hello" => Some(SignerKind::Hello),
            _ => None,
        }
    }
}

/// The folder the pin signer seals its key in: `$ORCH_GUARD_DIR`, else `orch-guard` in the OS's
/// config folder.
pub fn guard_dir() -> Result<PathBuf, String> {
    if let Some(dir) = std::env::var_os("ORCH_GUARD_DIR") {
        return Ok(PathBuf::from(dir));
    }
    let base = if cfg!(windows) {
        std::env::var_os("APPDATA").map(PathBuf::from)
    } else {
        std::env::var_os("XDG_CONFIG_HOME").map(PathBuf::from).or_else(|| std::env::var_os("HOME").map(|home| PathBuf::from(home).join(".config")))
    };
    base.map(|b| b.join("orch-guard")).ok_or_else(|| "no config folder: set ORCH_GUARD_DIR".into())
}

/// The pin signer's sealed key for the key named `key_name`.
pub fn sealed_path(key_name: &str) -> Result<PathBuf, String> {
    Ok(guard_dir()?.join(format!("{key_name}.pin.json")))
}
