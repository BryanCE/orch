//! garm's history: every grant event, one line each, sealed with its keep's key (src/anchor.rs)
//! and chained to the line before by its SHA-256. Opening it replays every line through `State::step`, the rules the live calls
//! obey, so a line edited, added or removed outside garm refuses the whole history: nothing
//! is approved until it is restored. A line garm did not seal does not open; a history cut short,
//! copied back from before a write, or deleted falls behind the keep's mark. Each refuses the whole
//! history. The file is locked while
//! open, so one call at a time reads and writes it.

use std::fmt::{Display, Formatter};
use std::fs::{File, OpenOptions};
use std::io::{Read, Seek, SeekFrom, Write};
use std::path::Path;

use serde::{Deserialize, Serialize};
use sha2::{Digest as _, Sha256};

use crate::anchor::{Keep, Mark};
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
            Self::Io(e) => write!(f, "cannot use garm's history: {e}"),
            Self::Broken { line, why } => write!(f, "garm's history was changed outside garm at line {line}: {why}. Nothing is approved until it is restored."),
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
    mark: Mark,
    keep: Keep,
}

impl History {
    /// The history in `dir`, with its keep where garm keeps it (`Keep::for_history`).
    pub fn open(dir: &Path) -> Result<History, HistoryError> {
        let keep = Keep::for_history(dir).map_err(|why| HistoryError::Broken { line: 0, why })?;
        Self::kept(dir, keep)
    }

    /// The history in `dir`, sealed by `keep` and held to its mark: refused when a line does not
    /// open, or the history falls behind the mark or strays from it. One line past the mark is a
    /// write the mark never heard of, cut short by a crash, and moves the mark up to it.
    pub fn kept(dir: &Path, keep: Keep) -> Result<History, HistoryError> {
        std::fs::create_dir_all(dir)?;
        let mut file = OpenOptions::new().read(true).append(true).create(true).open(dir.join(HISTORY_FILE))?;
        file.lock()?;
        file.seek(SeekFrom::Start(0))?;
        let mut text = String::new();
        file.read_to_string(&mut text)?;
        let mut heads: Vec<[u8; 32]> = vec![[0; 32]];
        let mut state = State::default();
        let pieces: Vec<&str> = text.split('\n').collect();
        for (index, text) in pieces.iter().enumerate() {
            if text.is_empty() && index + 1 == pieces.len() { continue; }
            let line = index + 1;
            let head = heads[index];
            let plain = keep.open(text).ok_or_else(|| HistoryError::Broken { line, why: "garm did not seal it".into() })?;
            let parsed = serde_json::from_slice::<Line>(&plain).map_err(|_| HistoryError::Broken { line, why: "it is not a history line".into() })?;
            if parsed.prev != head { return Err(HistoryError::Broken { line, why: "it does not follow the line before it".into() }); }
            state.step(&parsed.event).map_err(|r| HistoryError::Broken { line, why: r.to_string() })?;
            heads.push(Sha256::digest(text.as_bytes()).into());
        }
        let count = heads.len() - 1;
        let mark = Mark { count: count as u64, head: heads[count] };
        let unreadable = |why: String| HistoryError::Broken { line: count, why };
        if let Some(anchored) = keep.mark().map_err(unreadable)? {
            let at = usize::try_from(anchored.count).map_err(|e| unreadable(e.to_string()))?;
            let behind = at > count;
            if behind || heads[at] != anchored.head || count > at + 1 {
                let why = if behind { format!("it holds {count} lines and garm wrote {at}: it was cut short or copied back") } else { "it is not the history garm's anchor marks".into() };
                return Err(HistoryError::Broken { line: count.min(at), why });
            }
            if count == at + 1 { keep.advance(mark).map_err(unreadable)?; }
        }
        Ok(History { file, state, mark, keep })
    }

    pub fn state(&self) -> &State { &self.state }

    pub fn record(&mut self, event: Event) -> Result<(), HistoryError> {
        self.state.step(&event).map_err(HistoryError::Refused)?;
        let plain = serde_json::to_vec(&Line { prev: self.mark.head, event }).map_err(|e| HistoryError::Io(std::io::Error::other(e)))?;
        let text = self.keep.seal(&plain).map_err(|why| HistoryError::Io(std::io::Error::other(why)))?;
        writeln!(self.file, "{text}")?;
        self.file.sync_data()?;
        self.mark = Mark { count: self.mark.count + 1, head: Sha256::digest(text.as_bytes()).into() };
        self.keep.advance(self.mark).map_err(|why| HistoryError::Io(std::io::Error::other(why)))
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeMap;
    use crate::grants::{Action, Decision, Event, Refused, Signing};
    use crate::anchor::Keep;
    use super::{History, HistoryError, HISTORY_FILE};
    fn dir() -> std::path::PathBuf { std::env::temp_dir().join(format!("garm-history-{}", crate::grants::mint_id().unwrap())) }
    /// The history in `path`, with its keep inside the same temp folder.
    fn open(path: &std::path::Path) -> Result<History, HistoryError> { History::kept(path, Keep::at(&path.join("keep")).unwrap()) }
    fn events() -> [Event; 3] {
        let action = Action { kind: "shell.exec".into(), params: BTreeMap::from([("command".into(), "ssh x".into())]) };
        [Event::Signing { signing: Signing::Off, at: 1 }, Event::Request { id: "r1".into(), action, by: None, at: 2 }, Event::Approve { id: "r1".into(), expires: 100, proof: None, at: 3 }]
    }
    #[test] fn reopening_replays_the_same_state() {
        let path = dir(); { let mut h = open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let h = open(&path).unwrap(); assert_eq!(h.state().signing(), Some(&Signing::Off));
        assert_eq!(h.state().entry("r1").unwrap().decision, Decision::Approved { expires: 100, proof: None });
        drop(h); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn an_edited_line_is_refused() {
        let path = dir(); { let mut h = open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let file = path.join(HISTORY_FILE); let text = std::fs::read_to_string(&file).unwrap(); let mut lines: Vec<String> = text.lines().map(str::to_owned).collect(); lines[2].replace_range(20..24, "AAAA"); std::fs::write(file, format!("{}\n", lines.join("\n"))).unwrap();
        assert!(matches!(open(&path), Err(HistoryError::Broken { line: 3, .. }))); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn a_removed_line_is_refused() {
        let path = dir(); { let mut h = open(&path).unwrap(); for e in events() { h.record(e).unwrap(); } }
        let file = path.join(HISTORY_FILE); let text = std::fs::read_to_string(&file).unwrap(); let mut lines: Vec<&str> = text.lines().collect(); lines.remove(1); std::fs::write(file, format!("{}\n", lines.join("\n"))).unwrap();
        assert!(matches!(open(&path), Err(HistoryError::Broken { line: 2, .. }))); std::fs::remove_dir_all(path).unwrap();
    }
    #[test] fn a_refused_event_is_not_written() {
        let path = dir(); let mut h = open(&path).unwrap(); h.record(Event::Signing { signing: Signing::Off, at: 1 }).unwrap();
        assert!(matches!(h.record(Event::Deny { id: "nope".into(), at: 2 }), Err(HistoryError::Refused(Refused::Unknown(_))))); drop(h);
        assert_eq!(std::fs::read_to_string(path.join(HISTORY_FILE)).unwrap().lines().count(), 1); assert!(open(&path).is_ok()); std::fs::remove_dir_all(path).unwrap();
    }
}
