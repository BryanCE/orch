# orch-guard: the human's consent to what an agent does

orch-guard is a grant system any tool can use, and orch's own. A client asks it to approve an exact
action; the human approves with a signature from a key only they can use; the client spends the
approval once. orch ships orch-guard inside its package and drives it everywhere a human decides
(`orch settings`, `orch grant`, doctor), so an orch user never meets it as a separate tool. It lives
in `packages/guard/` as its own crate so it can be published alone.

## Threat model: layers the user chooses
Almost every agent is well-meaning: the threat is an agent that takes a shortcut around a gate to
finish its task (runs `orch grant` itself, edits a store, flips a setting). Each layer stops more;
the user picks how far to go, and nothing past layer 2 is ever required.

1. **orch alone, signing off.** Gated actions wait for the human's answer in a terminal. Chosen in
   `orch setup` or on the `grants.signer` row.
2. **orch with orch-guard and a signer (the normal setup).** orch-guard runs as the user. Only the
   human's signature approves: a TPM key with a PIN, orch-guard's own PIN key, Windows Hello, later a
   FIDO2 key. orch-guard's history is its own file, chained line to line and replayed through the
   same rules on every read, so a line edited, added or removed outside orch-guard refuses
   everything until it is restored. Changing or turning off the signer takes its own signature.
   Enough for every well-meaning agent.
3. **Add-ons for a hostile model**, each a choice:
   - orch-guard under its own system account (a Windows service, or a Linux user where sudo takes a
     password), so the user's processes cannot write its history or binary.
   - Sandboxed agents that cannot write orch's or orch-guard's files at all.
   - A remote orch-guard on another machine.

## The protocol
One JSON call in, one JSON answer out: `orch-guard call` reads a call on stdin and prints
`{"ok": ...}` or `{"refused": {"code", "message"}}`. The calls (`packages/guard/src/call.rs`):
`state`, `pending`, `request`, `approve` (signing off only), `deny`, `challenge`, `approve-signed`,
`admit`, `spend`, `set-signing`. orch-guard knows nothing of a client's actions: an action is a kind
and string params, and the human's signature covers their canonical bytes. The same calls will be
served on a socket when orch-guard runs as a service (layer 3).

The human signs in a terminal only: `orch-guard sign` shows the action from the exact bytes it
signs, asks for the PIN, and prints the signature, which the client hands back in `approve-signed`.

## How the human approves
- **Not chosen**: nothing is approved; the client tells the human to choose.
- **Off**, by the human's choice: a plain `approve` stands. orch lets only the operator's terminal
  send it.
- **A signer**: only its signature, over a challenge orch-guard issued for exactly that request,
  approves; every admission and spend checks the signature again against the signer set now.
  Changing the signer or turning signing off spends a `guard.signing` approval it signed.

## Components
- `src/grants.rs`: the state machine. `State::step` is the only way an event changes anything,
  live and on replay.
- `src/history.rs`: the history file, `history.jsonl` in orch-guard's folder (`$ORCH_GUARD_DIR`; orch
  sets it to `$ORCH_DIR/guard`), locked while one call runs.
- `src/call.rs`: the protocol.
- `src/consent.rs`, `src/keys.rs`: the verifier, held to `laws/Consent.bend`.
- Signers (`src/signer.rs`): `tpm`, `pin`, `hello`; WSL reaches the Windows ones through
  orch-guard's Windows build over interop.

## Milestones
1. Signers and the verifier. Done.
2. orch-guard owns the grants: the state machine, the history, the protocol. Done.
3. orch is a client: `guard.ts` and the grant handlers call orch-guard, and orch keeps only who
   may ask (the operator, `laws/Operator.bend`) and its own actions' kinds. The grant and signing
   laws live in `packages/guard/laws/` (`Grants.bend`, `Signing.bend`), over facts
   `examples/grant_facts.rs` takes from `call::answer`. Done.
4. Tamper checks for layer 2: orch-guard refuses when the TPM holds its key but the history says
   signing is off or not chosen; doctor shows the layer in use.
5. Layer 3 add-ons, one at a time, each a setting.

## Open
- A lost signer (forgotten PIN, TPM locked out) has no way back but starting a new history.
- A change of signer is approved for a kind (`to: tpm`), not for one exact new key.
