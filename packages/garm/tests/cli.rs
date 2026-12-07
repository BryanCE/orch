//! The command line a tool calls: `garm gate` and `garm pending`, run as a process.

use std::process::{Command, Output};

use garm::grants::mint_id;
use garm::ASKED_EXIT;

fn run(dir: &std::path::Path, args: &[&str]) -> Output {
    Command::new(env!("CARGO_BIN_EXE_garm")).args(args).env("GARM_DIR", dir).env("GARM_KEEP", dir.join("keep")).output().expect("run garm")
}

#[test]
fn a_gate_asks_once_waits_with_exit_2_and_the_request_is_pending() {
    let dir = std::env::temp_dir().join(format!("garm-cli-{}", mint_id().expect("id")));
    let first = run(&dir, &["gate", "shell.exec", "command=ssh prod", "--by", "pi"]);
    assert_eq!(first.status.code(), Some(ASKED_EXIT));
    let out = String::from_utf8(first.stdout).expect("utf8");
    let id = out.trim().strip_prefix("asked ").expect("asked <id>").to_owned();
    let stderr = String::from_utf8(first.stderr).expect("utf8");
    assert!(stderr.contains(&format!("garm approve {id}")), "{stderr}");
    assert!(stderr.contains("not chosen"), "{stderr}");

    let again = run(&dir, &["gate", "shell.exec", "command=ssh prod"]);
    assert_eq!(String::from_utf8(again.stdout).expect("utf8").trim(), format!("asked {id}"));

    let pending = String::from_utf8(run(&dir, &["pending"]).stdout).expect("utf8");
    assert!(pending.contains(&format!("{id} (asked by pi)")) && pending.contains("command: ssh prod"), "{pending}");

    let bad = run(&dir, &["gate", "shell.exec", "no-equals"]);
    assert_eq!(bad.status.code(), Some(1));
    let _ = std::fs::remove_dir_all(&dir);
}
