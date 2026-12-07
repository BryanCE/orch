//! garm's keep: the key that seals its history, and the mark of how far garm wrote it, kept apart
//! from the history in a folder of their own. Every history line and the mark are sealed with the
//! key (ChaCha20-Poly1305), so only garm reads or writes them: a line written by anything else
//! does not open. A history cut short, copied back from before a write, or deleted falls behind
//! the mark and is refused. The keep is `$GARM_KEEP/<history>`, else under the OS's local data
//! folder, named for the history it keeps: away from the history, so tampering with one needs
//! finding and matching the other.

use std::fs::OpenOptions;
use std::io::Write;
use std::path::{Path, PathBuf};

use base64::{engine::general_purpose::STANDARD, Engine};
use chacha20poly1305::aead::{Aead, KeyInit};
use chacha20poly1305::ChaCha20Poly1305;
use serde::{Deserialize, Serialize};
use sha2::{Digest as _, Sha256};

const KEY_FILE: &str = "seal.key";
const MARK_FILE: &str = "mark";

/// How far the history has been written: its line count and the SHA-256 of its last line.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct Mark {
    pub count: u64,
    #[serde(with = "hex")]
    pub head: [u8; 32],
}

/// One history's keep: its sealing key and its mark.
pub struct Keep {
    dir: PathBuf,
    cipher: ChaCha20Poly1305,
}

impl Keep {
    /// The keep at `dir`. A keep with no key yet gets a fresh one, unless it holds a mark: a mark
    /// with no key is a keep tampered with, and nothing it guarded opens again.
    pub fn at(dir: &Path) -> Result<Keep, String> {
        std::fs::create_dir_all(dir).map_err(|e| format!("cannot make garm's keep at {}: {e}", dir.display()))?;
        let key_path = dir.join(KEY_FILE);
        let key = match std::fs::read(&key_path) {
            Ok(bytes) => <[u8; 32]>::try_from(bytes.as_slice()).map_err(|_| format!("garm's key at {} is not a key", key_path.display()))?,
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => {
                if dir.join(MARK_FILE).exists() { return Err(format!("garm's key at {} is gone: what it sealed cannot be opened", key_path.display())); }
                let mut key = [0u8; 32];
                getrandom::fill(&mut key).map_err(|e| e.to_string())?;
                write_private(&key_path, &key)?;
                key
            }
            Err(e) => return Err(format!("cannot read garm's key at {}: {e}", key_path.display())),
        };
        Ok(Keep { dir: dir.to_path_buf(), cipher: ChaCha20Poly1305::new(&key.into()) })
    }

    /// The keep for the history in `history_dir`: `$GARM_KEEP`, else the OS's local data folder,
    /// then a folder named for the history.
    pub fn for_history(history_dir: &Path) -> Result<Keep, String> {
        let base = match std::env::var_os("GARM_KEEP") {
            Some(base) if !base.is_empty() => PathBuf::from(base),
            _ => local_data()?.join("garm").join("keep"),
        };
        let absolute = std::path::absolute(history_dir).map_err(|e| e.to_string())?;
        let name = hex::encode(&Sha256::digest(absolute.to_string_lossy().as_bytes())[..16]);
        Keep::at(&base.join(name))
    }

    /// `plain`, sealed: base64 of a fresh nonce then the ciphertext.
    pub fn seal(&self, plain: &[u8]) -> Result<String, String> {
        let mut nonce = [0u8; 12];
        getrandom::fill(&mut nonce).map_err(|e| e.to_string())?;
        let sealed = self.cipher.encrypt(&nonce.into(), plain).map_err(|_| "cannot seal".to_owned())?;
        Ok(STANDARD.encode([nonce.as_slice(), sealed.as_slice()].concat()))
    }

    /// What `sealed` holds, if this keep's key sealed it.
    pub fn open(&self, sealed: &str) -> Option<Vec<u8>> {
        let bytes = STANDARD.decode(sealed).ok()?;
        if bytes.len() < 12 { return None; }
        let (nonce, body) = bytes.split_at(12);
        let nonce: [u8; 12] = nonce.try_into().ok()?;
        self.cipher.decrypt(&nonce.into(), body).ok()
    }

    /// The mark last advanced to, or None when garm never wrote this history.
    pub fn mark(&self) -> Result<Option<Mark>, String> {
        let path = self.dir.join(MARK_FILE);
        let text = match std::fs::read_to_string(&path) {
            Ok(text) => text,
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(None),
            Err(e) => return Err(format!("cannot read garm's mark: {e}")),
        };
        let plain = self.open(text.trim()).ok_or("garm's mark was not sealed by garm")?;
        serde_json::from_slice(&plain).map(Some).map_err(|e| format!("garm's mark is not a mark: {e}"))
    }

    /// Move the mark to `mark`, after the history holds it.
    pub fn advance(&self, mark: Mark) -> Result<(), String> {
        let sealed = self.seal(&serde_json::to_vec(&mark).map_err(|e| e.to_string())?)?;
        let path = self.dir.join(MARK_FILE);
        let staged = path.with_extension("next");
        write_private(&staged, sealed.as_bytes())?;
        std::fs::rename(&staged, &path).map_err(|e| format!("cannot move garm's mark: {e}"))
    }
}

/// Write `bytes` to a file only this user reads.
fn write_private(path: &Path, bytes: &[u8]) -> Result<(), String> {
    let mut options = OpenOptions::new();
    options.write(true).create(true).truncate(true);
    #[cfg(unix)]
    std::os::unix::fs::OpenOptionsExt::mode(&mut options, 0o600);
    let mut file = options.open(path).map_err(|e| format!("cannot write {}: {e}", path.display()))?;
    file.write_all(bytes).and_then(|()| file.sync_all()).map_err(|e| format!("cannot write {}: {e}", path.display()))
}

fn local_data() -> Result<PathBuf, String> {
    let base = if cfg!(windows) {
        std::env::var_os("LOCALAPPDATA").map(PathBuf::from)
    } else {
        std::env::var_os("XDG_DATA_HOME").map(PathBuf::from).or_else(|| std::env::var_os("HOME").map(|home| PathBuf::from(home).join(".local").join("share")))
    };
    base.ok_or_else(|| "no local data folder: set GARM_KEEP".into())
}
