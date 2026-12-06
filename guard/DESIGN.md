# orch-guard: proof of who is acting, enforced by the OS and by hardware

The end state: the OS tells orch which agent a caller is, and hardware tells orch that the human
is present. Nothing an agent can read, write or run changes either answer. Every milestone below
is a step toward that end state; none is thrown away.

## The problem
An AI agent runs as the human's OS user. It can read every file the human can, write the store,
stop orchd and start a patched one, forge the pid it reports, and run a gated command without
asking anyone. Every coding-agent harness shares this; approval prompts in a terminal are the
industry's answer, and they are routinely bypassed.

## Threat model: reasonable, not paranoid
Agents act as the human on the machine, and they are not hostile. The threat is a well-meaning
agent that goes around a gate with the tools it normally uses, to finish its task: it runs
`orch grant` itself, writes an approval row with sqlite, sets an env var to look like the operator,
or restarts orchd. Every check here stops that. An agent written to attack orch is out of scope:
keyloggers, cracking a key file offline, faking a prompt, injecting keystrokes into one.

## The answer, in two proofs
1. **Identity by the OS: which agent is calling.** orch-guard owns the socket orch is reached on.
   The kernel reports the real pid and uid of every connection (`SO_PEERCRED`, `getpeereid`,
   `GetNamedPipeClientProcessId`). Agents run sandboxed, each reaching orch only through its own
   socket that orch-guard hands into its sandbox, so the socket a call arrives on names the agent.
   A caller never states who it is.
2. **Consent by hardware: the human is present.** The human's key lives in hardware: TPM, Secure
   Enclave, Windows Hello, a FIDO2 key. Using it takes a fingerprint, face, PIN or touch. orch-guard
   keeps only the public key. A human-only action (deciding a grant first) needs a signature, made
   with user verification, over a challenge orch-guard built from the exact action. The challenge
   never leaves orch-guard, and the prompt shows orch-guard's own rendering of the action.

## Rollout: opt-in until proven
Nothing here blocks anyone until it is built and proven. Each proof is a setting a user turns on
(identity through orch-guard, signed grants, sandboxed agents), off by default while it matures; a
user can always run without them. When a proof is off, orch behaves as it does today. The laws
cover both modes: with a proof on, the law it enforces holds; with it off, nothing claims it does.

## Components
- **orch-guard** (Rust, `packages/guard/`): a single binary per OS, installed root-owned. It owns the
  socket, authenticates peers, stamps verified identity onto every request it forwards to orchd,
  runs the human signer, keeps challenges, verifies signatures, and launches agents into their
  sandboxes. It is the trusted computing base: everything else is untrusted.
- **orchd** (TypeScript): orchestration, adapters, plexers, the store, the web. It trusts identity
  only when orch-guard stamped it, and treats a grant as approved only when orch-guard verified its
  signature. Rule 21's client and server seam stays as it is.
- **The signed ledger**: an approval row carries the human's signature. Before a spend, orch-guard
  verifies it against the enrolled key, so a row an agent wrote with sqlite is never spent.
- **Signers**, one interface (`enroll`, `sign`, `forget`). Nothing extra is ever required, neither
  hardware nor OS setup: orch-guard's own PIN works everywhere, and a platform signer is used where
  the human already has one set up. A FIDO2 key is an option, never a requirement.
  - Any OS, the default: orch-guard's own PIN. orch-guard makes the key and keeps it encrypted with
    Argon2id under a PIN the human types at orch-guard's prompt. An agent that runs `orch-guard sign`
    meets the same prompt and cannot answer it.
  - Windows, the default where there is a TPM (every Windows 11 machine): a P-256 key inside the
    TPM through the Platform Crypto Provider, used only with the human's PIN. No Hello and no
    account password. The TPM's lockout stops a guesser, so an agent fumbling at the key locks it
    and the human notices. WSL reaches it through orch-guard's Windows build over interop.
  - Windows: Windows Hello, where it is set up (it needs an account password first): a face or fingerprint where
    there is a sensor, else the Hello PIN; the key is TPM-backed where there is a TPM. WSL reaches it
    over interop, so a WSL-only machine uses it too.
  - macOS: a Secure Enclave key unlocked with Touch ID on machines that have them; else the login
    password through `LocalAuthentication`.
  - Linux: a TPM2 key with a PIN where there is a TPM.
  - Any OS, optional: a FIDO2 security key.
  - Later: a phone, with the action shown on the phone.
- **Sandboxes**, one per platform: Linux bubblewrap or Landlock with an unprivileged user namespace;
  macOS a separate user or the sandbox profile; Windows an AppContainer or a separate user. In each,
  the agent sees its project, its own orch socket, and nothing of orch's store, keys or token.

## Milestones
1. **The signer.** `packages/guard/`: the signer trait, orch-guard's own PIN signer, and the
   platform signers: Windows Hello (WSL included), then macOS, then Linux TPM2. `orch-guard enroll`, `orch-guard sign`, `orch-guard forget`, and `orch-guard verify`. Built for
   every target with `cargo zigbuild`.
2. **orch-guard owns the socket.** Peer credentials, verified identity stamped on every request.
   orchd refuses anything orch-guard did not stamp. The client-reported pid is gone.
3. **Human-only grants.** Built. orch-guard ships inside orch (`dist/guard/`, one binary per
   platform, built by `scripts/build-guard.ts`); orchd and the CLI run that copy, nothing is
   installed apart. The human picks a signer in `orch settings` (the `grants.signer` row): orch
   hands the terminal to `orch-guard enroll`, and orchd keeps the public key in `grant_signers`.
   While a signer is set, `orch grant <id>` has `orch-guard sign` sign orchd's challenge
   (`grant_challenges`) for the request; orchd checks it with `orch-guard verify` against the stored
   key and keeps it in `grant_signatures`; admission and spend check it again. Changing or turning
   off the signer takes a `signer.change` grant the current signer signed. Laws:
   `packages/orch/laws/SignedGrants*.bend` hold orchd's decision to `decide_grant`;
   `packages/orch/laws/Signer*.bend` hold `setSigner`.
   Open: a lost signer (a forgotten PIN, a TPM locked out) has no way back yet but resetting the
   store.
Milestones 4 and 5 are hardening for a user who wants it, past the threat model above; each is a
setting, off by default.

4. **Root-owned install.** orch-guard and the enrolled public keys are root-owned. Enrolling or
   replacing a key needs elevation once.
5. **Sandboxed agents.** orch-guard launches every agent into its sandbox with its own socket.
   Skipping the gate stops being possible, not just discouraged.
6. **Phone approval** from anywhere.

## Laws, added as each milestone lands
- Identity: a request reaches orchd only with orch-guard's stamp; the stamp names the agent the
  socket belongs to; the operator is only the enrolled human.
- Consent: a human-only action runs only with a valid signature over its exact digest; a challenge
  is spent once; a signature for one action never authorizes another.
- Ledger: a spend re-verifies; a row without a valid signature is never spent.
- The grant state machine (already proven in `packages/orch/laws/Grants*.bend`).

## Known limits to close
- Out of scope by the threat model, and closed only by milestones 4 and 5 if at all: a same-user
  program can log the PIN as it is typed, copy the encrypted key and guess at it, or draw a fake
  prompt. A platform signer (Hello, Touch ID, a TPM PIN) narrows the first two.
- orch on a remote machine over SSH needs the human's local device to sign; that comes with the phone.

## Open
- Whether orch-guard ships as its own tool any agent harness can use, with orch its first client.
