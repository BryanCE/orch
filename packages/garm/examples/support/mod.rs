//! What the facts examples share: where a generated laws file goes.
use std::path::PathBuf;

/// Write one generated file under laws/. Cargo names the package directory when the example runs,
/// never at build time: a shared target directory can hold a binary built in another checkout.
pub fn write_laws_file(file: &str, text: String) {
    let dir = std::env::var_os("CARGO_MANIFEST_DIR").expect("run it with cargo run --example, which names the package directory");
    let path = PathBuf::from(dir).join("laws").join(file);
    std::fs::write(&path, text).unwrap_or_else(|e| panic!("cannot write {}: {e}", path.display()));
}
