//! orch-guard: proof of who is acting. See guard/DESIGN.md at the repo root for the end state and
//! laws/ for the model this code is held to.

pub mod config;
pub mod consent;
pub mod keys;
pub mod ledger;
#[cfg(unix)]
pub mod orchd;
pub mod pin;
pub mod signer;
pub mod wsl;

#[cfg(windows)]
pub mod hello;
#[cfg(windows)]
pub mod tpm;

/// The exit code orch-guard gives when the human did not sign, so a caller across WSL interop
/// tells a "no" from a failure.
pub const CANCELLED_EXIT: i32 = 3;
