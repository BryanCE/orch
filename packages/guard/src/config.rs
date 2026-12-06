//! orch-guard's folder and settings. The folder is `$ORCH_GUARD_DIR`, else `orch-guard` in the OS's
//! config folder. `setup` writes config.json there; it is the one place a setting lives.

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

    pub fn describe(self) -> &'static str {
        match self {
            SignerKind::Tpm => "a TPM key, unlocked with your PIN",
            SignerKind::Pin => "orch-guard's own key, unlocked with your PIN",
            SignerKind::Hello => "Windows Hello",
        }
    }
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Config {
    pub signer: SignerKind,
    /// The name the TPM or Windows Hello keeps the key under.
    pub key_name: String,
    /// Under WSL: orch-guard's Windows build, which reaches the TPM and Windows Hello.
    pub windows_exe: Option<PathBuf>,
    /// How long a challenge stays good, in ms.
    pub challenge_ttl_ms: u64,
}

impl Config {
    /// A new setup's settings; config.json holds them from then on.
    pub fn new(signer: SignerKind, windows_exe: Option<PathBuf>) -> Config {
        Config { signer, key_name: "orch-guard".into(), windows_exe, challenge_ttl_ms: 120_000 }
    }
}

/// orch-guard's folder.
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

pub struct Paths {
    pub config: PathBuf,
    /// The enrolled public key.
    pub key: PathBuf,
    /// The pin signer's sealed key.
    pub sealed: PathBuf,
}

pub fn paths() -> Result<Paths, String> {
    let dir = guard_dir()?;
    Ok(Paths { config: dir.join("config.json"), key: dir.join("key.json"), sealed: dir.join("pin-key.json") })
}
