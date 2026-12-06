//! orch-guard's history: every grant event, one JSON line each, each chained to the line before
//! by its SHA-256. Opening it replays every line through `State::step`, the rules the live calls
//! obey, so a line edited, added or removed outside orch-guard refuses the whole history: nothing
//! is approved until it is restored. The file is locked while open, so one call at a time reads
//! and writes it.

use std::fmt::{Display, Formatter};
use std::fs::{File, OpenOptions};
use std::io::{Read, Seek, SeekFrom, Write};
use std::path::Path;

use serde::{Deserialize, Serialize};
use sha2::{Digest as _, Sha256};

use crate::grants::{Event, Refused, State};

pub const HISTORY_FILE: &str = "history.jsonl";

#[derive(Serialize, Deserialize)]
struct Line {
    #[serde(with = "hex")]
    prev: [u8; 32],
    event: Event,
}

#[derive(Debug)]
pub enum HistoryError {
    Io(std::io::Error),
    /// Line `line` (from 1) does not parse, chain or pass the rules.
    Broken { line: usize, why: String },
    /// The rules refuse the event; nothing was written.
    Refused(Refused),
}

impl Display for HistoryError {
    fn fmt(&self, f: &mut Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Io(e) => write!(f, "cannot use orch-guard's history: {e}"),
            Self::Broken { line, why } => write!(f, "orch-guard's history was changed outside orch-guard at line {line}: {why}. Nothing is approved until it is restored."),
            Self::Refused(r) => Display::fmt(r, f),
        }
    }
}

impl std::error::Error for HistoryError {}
impl From<std::io::Error> for HistoryError {
    fn from(error: std::io::Error) -> Self { Self::Io(error) }
}

pub struct History {
    file: File,
    state: State,
    head: [u8; 32],
}

impl History {
    pub fn open(dir: &Path) -> Result<History, HistoryError> {
        std::fs::create_dir_all(dir)?;
        let mut file = OpenOptions::new().read(true).append(true).create(true).open(dir.join(HISTORY_FILE))?;
        file.lock()?;
        file.seek(SeekFrom::Start(0))?;
        let mut text = String::new();
        file.read_to_string(&mut text)?;
        let mut head = [0; 32];
        let mut state = State::default();
        let pieces: Vec<&str> = text.split('\n').collect();
        for (index, text) in pieces.iter().enumerate() {
            if text.is_empty() && index + 1 == pieces.len() { continue; }
            let line = index + 1;
            let parsed = serde_json::from_str::<Line>(text).map_err(|_| HistoryError::Broken { line, why: "it is not a history line".into() })?;
            if parsed.prev != head { return Err(HistoryError::Broken { line, why: "it does not follow the line before it".into() }); }
            state.step(&parsed.event).map_err(|r| HistoryError::Broken { line, why: r.to_string() })?;
            head = Sha256::digest(text.as_bytes()).into();
        }
        Ok(History { file, state, head })
    }

    pub fn state(&self) -> &State { &self.state }

    pub fn record(&mut self, event: Event) -> Result<(), HistoryError> {
        self.state.step(&event).map_err(HistoryError::Refused)?;
        let text = serde_json::to_string(&Line { prev: self.head, event }).map_err(|e| HistoryError::Io(std::io::Error::other(e)))?;
        writeln!(self.file, "{text}")?;
        self.file.sync_data()?;
        self.head = Sha256::digest(text.as_bytes()).into();
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeMap;
    use crate::grants::{Action, Decision, Event, Refused, Signing};
    use super::{History, HistoryError, HISTORY_FILE};
    fn dir() -> std::path::PathBuf { std::env::temp_dir().join(format!("orch-guard-history-{}", crate::grants::mint_id().unwrap())) }
    fn events() -> [Event; 3] {
        let action = Action { kind: "command.run".into(), params: BTreeMap::from([("command".into(), "ssh x".into())]) };
        [Event::Signing { signing: Signing::Off, at: 1 }, Event::Request { id: "r1".into(), action, by: None, at: 2 }, Event::Approve { id: "r1".into(), expires: 100, proof: None, at: 3 }]
    }
    #[test] fn reopening_replays_the_same_state() {
        let path = dir(); { let mut h = History::open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let h = History::open(&path).unwrap(); assert_eq!(h.state().signing(), Some(&Signing::Off));
        assert_eq!(h.state().entry("r1").unwrap().decision, Decision::Approved { expires: 100, proof: None });
        drop(h); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn an_edited_line_is_refused() {
        let path = dir(); { let mut h = History::open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let file = path.join(HISTORY_FILE); let text = std::fs::read_to_string(&file).unwrap().replace("ssh x", "ssh y"); std::fs::write(file, text).unwrap();
        assert!(matches!(History::open(&path), Err(HistoryError::Broken { line: 3, .. }))); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn a_removed_line_is_refused() {
        let path = dir(); { let mut h = History::open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let file = path.join(HISTORY_FILE); let text = std::fs::read_to_string(&file).unwrap(); let mut lines: Vec<&str> = text.lines().collect(); lines.remove(1); std::fs::write(file, format!("{}\n", lines.join("\n"))).unwrap();
        assert!(matches!(History::open(&path), Err(HistoryError::Broken { line: 2, .. }))); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn a_refused_event_is_not_written() {
        let path = dir(); let mut h = History::open(&path).unwrap(); h.record(Event::Signing { signing: Signing::Off, at: 1 }).unwrap();
        assert!(matches!(h.record(Event::Deny { id: "nope".into(), at: 2 }), Err(HistoryError::Refused(Refused::Unknown(_))))); drop(h);
        assert_eq!(std::fs::read_to_string(path.join(HISTORY_FILE)).unwrap().lines().count(), 1); assert!(History::open(&path).is_ok()); std::fs::remove_dir_all(path).unwrap();
    }
}
