# Human proof for grants

Goal: a grant is decided only by the human, proven by something an agent running as the same OS
user cannot do or read. It must work on any OS, from the CLI, in a few seconds.

## Done
- Fail-closed identity. A governed write with no credential is refused. Operator rights go only to
  a caller registered as the operator. A harness session, a failed claim and an unknown caller get
  none (`governance.ts`, `policy/caller.ts`, `policy/ownership.ts`, `docs/rules/authority.md`).
- Grant states are a state machine the writers enforce: pending → approved | denied, approved →
  spent. Denied and spent are final. Proven in `packages/orch/laws/Grants*.bend` against the real
  writers.

## What an agent can still do today
Every check above reads files and processes the agent's OS user can also reach:
- forge a credential: send a pid that is not its own, from a process outside its tree;
- write the store: insert a `grant_approvals` row with sqlite directly;
- replace orchd: stop it and start a patched copy on the same socket;
- skip the gate: run a gated command without asking orchd at all.
So a signature at decision time is not enough. The proof has to travel with the approval and be
checked where it is used, against a key the agent cannot replace.

## Design
1. Enroll. `orch human enroll` has orchd run a signer that makes a key in hardware (TPM, Secure
   Enclave, security key) and returns only its public key. The public key is the human's identity.
2. Decide. `orch grant <id>`: orchd builds a one-use challenge from a random nonce and the request's
   digest (id, action hash, decision, expiry). It never leaves orchd. orchd runs the signer with
   the challenge and its own rendering of the action. The human touches or looks. orchd verifies the
   signature with `node:crypto` (user verification required) and stores it in the approval row.
3. Spend. Before spending, orchd re-verifies the stored signature against the enrolled key. A row an
   agent wrote with sqlite has no valid signature and is never spent.
4. Signer port. One JSON-over-stdio contract, `enroll` and `sign`, with adapters per platform,
   chosen in settings (Rule 9 shape: port, adapter, capability).

## Iterations
1. Protocol and verification in orchd, with the first adapter: OpenSSH security keys
   (`ssh-keygen -t ed25519-sk -O verify-required`, `ssh-keygen -Y sign`). Works on Linux, macOS and
   Windows with a FIDO2 key. Needs a `signature` column on `grant_approvals`: a migration, so
   Bryan's `bun db:gen` and `bun db:mig`.
2. `orch-human`, a Rust signer: Windows Hello (also from WSL, over interop), macOS Secure Enclave
   with Touch ID, Linux TPM2 with a PIN. Same contract, no new hardware.
3. Protect what verifies: the enrolled public key in a root-owned file (enroll needs sudo or admin
   once), and the orch install root-owned, so an agent can neither swap the key nor patch the
   verifier.
4. Phone approval from anywhere, with the action shown on the phone (trusted rendering).
5. Isolation: agents under their own OS user or a container, so skipping the gate is not possible.
   Until then grants stop an agent that works through orch's tool gate, not one that sets out to
   evade it.

## Laws to add as each lands
- A human-only action runs only with a valid signature over its exact digest.
- A challenge is spent once; a signature for one action never authorizes another.
- A spend re-verifies; a row without a valid signature is never spent.
- Operator is proven, never a default (caller kind table over every credential shape).

## Open
- Which adapter first for Bryan's machines: a FIDO2 key (iteration 1) or Windows Hello (iteration 2).
