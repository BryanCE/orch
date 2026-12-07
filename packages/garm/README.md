# garm

garm stands between an AI agent and the actions you have not approved. An agent asks; garm records
the exact action and waits. Only you approve it, with your PIN on a hardware key, and the approval
covers that one action, once, for a few minutes. Nothing the agent says or writes counts as your
answer.

Agents are usually well-meaning. garm is for the day one is not, or is simply wrong in a way that
costs you: a push to the wrong branch, an ssh into production, a deploy nobody reviewed.

## The name

In Norse myth, **Garm** (Old Norse *Garmr*) is the hound that guards the gate of Hel, the realm of
the dead, chained before the cave Gnipahellir.

- The poem *Grímnismál* names him the best of all hounds.
- In *Völuspá*, the seeress returns to one line again and again as the end of the world draws near:
  *Garm bays loud before Gnipahellir; the fetter breaks and the wolf runs free.*
- At Ragnarök, Snorri's *Gylfaginning* has Garm break loose and fight the god Týr, and each kills
  the other.

An agent that runs off the rails can take you somewhere you do not want to go. garm guards that gate.

## How it works

1. A tool asks before an action: `garm gate <kind> name=value ...`. If you approved exactly that
   action, garm spends the approval and exits 0. If not, it records a request, prints its id, and
   exits 2.
2. You see what waits: `garm pending`.
3. You approve one: `garm approve <id>`. garm shows you the exact action, from the bytes your key
   signs, and asks for your PIN. Your key signs; garm checks the signature and records the approval.
4. The tool runs `garm gate` again, and this time it passes, once.

garm keeps everything in one append-only history. Every line is sealed with a key only garm holds
(ChaCha20-Poly1305) and chained to the line before by hash, and garm replays the whole history
through its rules on every call. The key, and a sealed mark of how far garm wrote, live in garm's
keep, a separate folder away from the history. garm refuses the whole history if:

- a line was written by anything but garm: it does not open
- a line was edited or removed: the chain breaks
- the history was cut short, copied back from an older copy, or deleted: it falls behind the mark

## How you approve

Choose once with `garm signing <choice>`:

| Choice | What proves it is you | Where |
|---|---|---|
| `tpm` | a key in this machine's TPM, unlocked with your PIN | Windows, or Linux under WSL |
| `hello` | Windows Hello: face, fingerprint or PIN | Windows, or Linux under WSL |
| `pin` | garm's own key, sealed with your PIN | any machine |
| `off` | your answer at the terminal, with no signature | any machine |

Until you choose, garm approves nothing. Once a signer is set, changing it or turning it off takes
that signer's own signature, so nothing can quietly switch it off for you.

`garm test` signs an action that approves nothing and checks garm accepts it: a quick way to see
your key works.

## Rules garm keeps

These are stated as laws in `laws/` and checked against the real code on every build:

- With nothing chosen, nothing is approved.
- With a signer set, nothing unsigned is approved, and a signature from any other key is refused.
- An approval covers only the action it was made for, and passes once.
- A request is decided once: approved or denied, never both, never twice.
- A set signer changes only with its own signature.

## Using it from a tool

The command line covers most tools: call `garm gate` before the action, and on exit 2 tell the
person the request id. Exit 0 means approved and spent; exit 1 means garm could not answer, and the
action must not run.

A program that wants more speaks garm's JSON protocol: `garm call` reads one call on stdin and
prints one answer. `PROTOCOL.md` describes every call, answer and refusal.

## Where garm keeps its files

The history: `$GARM_DIR`, else `garm/` in your OS's config folder. The keep: `$GARM_KEEP`, else
`garm/keep/` in your OS's local data folder, one folder per history. Environment variables set the
defaults: `GARM_KEY_NAME`, `GARM_APPROVAL_TTL_MS` and `GARM_CHALLENGE_TTL_MS`.

To start over, delete the history and its keep together; garm then approves nothing until you
choose again.

## What garm does not stop

garm decides what it is asked; a program can skip asking. Tampering takes finding the keep as well
as the history and changing both to match: copying the history and the keep back together, from
before a spend, is the one rollback garm cannot see from inside your account. A signer makes every
approval take your key. Running garm under its own account, where your programs cannot write its
files at all, closes the rest.
