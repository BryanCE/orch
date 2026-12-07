//! garm: a grant system for agents. An action an agent wants waits until a person approves
//! exactly that action, once, proven by a signer they hold. Any tool can use it through its command
//! line or its JSON protocol (PROTOCOL.md). laws/ holds the
//! model this code is held to.

pub mod anchor;
pub mod config;
pub mod consent;
pub mod call;
pub mod grants;
pub mod history;
pub mod human;
pub mod keys;
pub mod ledger;
pub mod pin;
pub mod signer;
pub mod wsl;

#[cfg(windows)]
pub mod hello;
#[cfg(windows)]
pub mod tpm;

/// The exit code garm gives when the human did not sign, so a caller across WSL interop
/// tells a "no" from a failure.
pub const CANCELLED_EXIT: i32 = 3;

/// The exit code `garm gate` gives when the action waits for approval.
pub const ASKED_EXIT: i32 = 2;
