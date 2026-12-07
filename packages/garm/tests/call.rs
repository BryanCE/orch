use std::process::{Command, Stdio};

fn call(directory: &std::path::Path, request: serde_json::Value) -> serde_json::Value {
    let mut child = Command::new(env!("CARGO_BIN_EXE_garm"))
        .arg("call").env("GARM_DIR", directory).env("GARM_KEEP", directory.join("keep")).stdin(Stdio::piped()).stdout(Stdio::piped()).spawn().unwrap();
    serde_json::to_writer(child.stdin.as_mut().unwrap(), &request).unwrap();
    drop(child.stdin.take());
    let output = child.wait_with_output().unwrap();
    assert!(output.status.success(), "{}", String::from_utf8_lossy(&output.stderr));
    serde_json::from_slice(&output.stdout).unwrap()
}

#[test]
fn a_client_asks_approves_and_spends_once() {
    let directory = std::env::temp_dir().join(format!("garm-call-{}", garm::grants::mint_id().unwrap()));
    std::fs::create_dir_all(&directory).unwrap();
    {
        assert_eq!(call(&directory, serde_json::json!({"op":"state"})), serde_json::json!({"ok":{"signing":null}}));
        assert_eq!(call(&directory, serde_json::json!({"op":"set-signing","to":"off","key_name":"k","key":null})), serde_json::json!({"ok":{"state":"set","signing":{"state":"off"}}}));
        let action = serde_json::json!({"kind":"shell.exec","params":{"command":"ssh x"}});
        let request = serde_json::json!({"op":"request","action":action,"by":"a1","reuse":true});
        let first = call(&directory, request.clone());
        assert_eq!(first["ok"]["new"], true);
        let id = first["ok"]["request"]["id"].clone();
        let second = call(&directory, request);
        assert_eq!(second["ok"]["new"], false);
        assert_eq!(second["ok"]["request"]["id"], id);
        assert_eq!(call(&directory, serde_json::json!({"op":"approve","id":id,"ttl_ms":60000}))["ok"]["id"], id);
        assert_eq!(call(&directory, serde_json::json!({"op":"admit","action":action})), serde_json::json!({"ok":{"granted":true}}));
        assert_eq!(call(&directory, serde_json::json!({"op":"spend","action":action,"by":"a1"})), serde_json::json!({"ok":{"spent":true,"id":id}}));
        assert_eq!(call(&directory, serde_json::json!({"op":"spend","action":action,"by":"a1"})), serde_json::json!({"ok":{"spent":false}}));
        assert_eq!(call(&directory, serde_json::json!({"op":"deny","id":"nope"}))["refused"]["code"], "unknown");
    }
    std::fs::remove_dir_all(directory).unwrap();
}
