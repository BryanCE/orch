//! A client for this machine's orchd: one JSON line per request over its unix socket, the way orch's
//! own CLI talks to it. orch-guard uses it to fetch a grant's challenge and hand back the signature.

use std::io::{BufRead, BufReader, Write};
use std::os::unix::net::UnixStream;
use std::path::PathBuf;

use serde_json::{json, Value};

/// orch's folder: `$ORCH_DIR`, else `~/.orch`, as orch itself finds it.
pub fn orch_dir() -> Result<PathBuf, String> {
    if let Some(dir) = std::env::var_os("ORCH_DIR") {
        return Ok(PathBuf::from(dir));
    }
    std::env::var_os("HOME").map(|home| PathBuf::from(home).join(".orch")).ok_or_else(|| "no orch folder: set ORCH_DIR".into())
}

/// One request to orchd, and its result. An error reply is orchd's message.
pub fn call(method: &str, params: Value) -> Result<Value, String> {
    let socket = orch_dir()?.join("orchd.sock");
    let mut stream = UnixStream::connect(&socket).map_err(|e| format!("orchd is not answering at {}: {e}", socket.display()))?;
    let request = json!({ "id": 1, "method": method, "params": params });
    stream.write_all(format!("{request}\n").as_bytes()).map_err(|e| e.to_string())?;
    for line in BufReader::new(stream).lines() {
        let line = line.map_err(|e| e.to_string())?;
        let Ok(reply) = serde_json::from_str::<Value>(&line) else { continue };
        if reply.get("id") != Some(&json!(1)) {
            continue;
        }
        if let Some(result) = reply.get("result") {
            return Ok(result.clone());
        }
        let message = reply.pointer("/error/message").and_then(Value::as_str).unwrap_or("orchd refused");
        return Err(message.to_owned());
    }
    Err("orchd closed the connection without answering".into())
}
