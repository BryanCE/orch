//! Where garm keeps its history and sealed keys, which signers there are, and the defaults it
//! runs with. Each default has an environment variable, and a client may pass its own on each call.

use std::path::PathBuf;

use serde::{Deserialize, Serialize};

/// Which signer proves the human.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum SignerKind {
    /// A key in the TPM, used only with the human's PIN; the TPM locks out a guesser.
    Tpm,
    /// garm's own PIN, with the key sealed in a file. Any OS, no TPM needed.
    Pin,
    /// Windows Hello, where it is set up.
    Hello,
}

impl SignerKind {
    pub fn name(self) -> &'static str {
        match self {
            SignerKind::Tpm => "tpm",
            SignerKind::Pin => "pin",
            SignerKind::Hello => "hello",
        }
    }

    pub fn parse(name: &str) -> Option<SignerKind> {
        match name {
            "tpm" => Some(SignerKind::Tpm),
            "pin" => Some(SignerKind::Pin),
            "hello" => Some(SignerKind::Hello),
            _ => None,
        }
    }
}

/// The folder the pin signer seals its key in: `$GARM_DIR`, else `garm` in the OS's
/// config folder.
pub fn garm_dir() -> Result<PathBuf, String> {
    if let Some(dir) = std::env::var_os("GARM_DIR") {
        return Ok(PathBuf::from(dir));
    }
    let base = if cfg!(windows) {
        std::env::var_os("APPDATA").map(PathBuf::from)
    } else {
        std::env::var_os("XDG_CONFIG_HOME").map(PathBuf::from).or_else(|| std::env::var_os("HOME").map(|home| PathBuf::from(home).join(".config")))
    };
    base.map(|b| b.join("garm")).ok_or_else(|| "no config folder: set GARM_DIR".into())
}

/// The pin signer's sealed key for the key named `key_name`.
pub fn sealed_path(key_name: &str) -> Result<PathBuf, String> {
    Ok(garm_dir()?.join(format!("{key_name}.pin.json")))
}

/// The key name garm enrolls under when run on its own: `GARM_KEY_NAME`, else
/// `garm`. A client driving the approval itself names its own.
pub fn key_name() -> String {
    std::env::var("GARM_KEY_NAME").unwrap_or_else(|_| "garm".to_owned())
}

/// How long an approval lasts, and how long a challenge waits to be signed, when garm runs
/// on its own: `GARM_APPROVAL_TTL_MS` and `GARM_CHALLENGE_TTL_MS`, else ten minutes and
/// two. A client calling by JSON passes its own on every call.
pub fn ttl() -> Result<crate::human::Ttl, String> {
    Ok(crate::human::Ttl { approval_ms: millis("GARM_APPROVAL_TTL_MS", 600_000)?, challenge_ms: millis("GARM_CHALLENGE_TTL_MS", 120_000)? })
}

fn millis(name: &str, default: u64) -> Result<u64, String> {
    match std::env::var(name) {
        Err(_) => Ok(default),
        Ok(text) => text.parse::<u64>().ok().filter(|ms| *ms > 0).ok_or_else(|| format!("{name} is not a positive number of milliseconds: {text}")),
    }
}
