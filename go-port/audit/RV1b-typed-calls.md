# RV1b typed-call review

Compared the current Go calls with the TypeScript twins named in `parity.tsv`. `same` means the TS keys/values and Go fields/values agree; wrappers are equivalent read/write entry points. No `RESULT` differences found.

| Go site | Method | TypeScript params | Go fields | Finding |
|---|---|---|---|---|
| `internal/commands/index/setup.go:183` | `catalogue-refresh` | `host: null` | `Host: nil` | same |
| `internal/commands/index/setup.go:224` | `setup-prerequisites` | `adapters, backends` | `Adapters, Backends` | same |
| `internal/commands/index/setup.go:272` | `setup-install` | `adapters, backends, bins` | `Adapters, Backends, Bins` | same |
| `internal/commands/index/setup.go:307` | `setup-integrate` | `adapters, runtime, copy` | `Adapters, Runtime, Copy` | same |
| `internal/commands/index/setup.go:430` | `notifier-probe` | `host: null` | `Host: nil` | same |
| `internal/commands/index/review.go:92` | `agent-worktree` | `key, action: "land"` | `Key, Action` | same |
| `internal/commands/index/review.go:113` | `agent-worktree` | `key, action: "remove"` | `Key, Action` | same |
| `internal/commands/index/review.go:152` | `message` | `target, text` | `Target, Text` | same |
| `internal/commands/index/review.go:233` | `reviews` | no params | no params | same |
| `internal/commands/index/council.go:72` | `council-round` | `name, cwd, subject` | `Name, Cwd, Subject` | same |
| `internal/commands/index/council.go:169` | `council-convene` | `name, cwd, form, plexer, tab, space, members` | `Name, Cwd, Form, Plexer, Tab, Space, Members` | same |
| `internal/commands/index/council.go:231` | `council-message` | `name, cwd, text` | `Name, Cwd, Text` | same |
| `internal/commands/index/council.go:395` | `council-scores` | `name, cwd` | `Name, Cwd` | same |
| `internal/commands/index/council.go:424` | `council-close` | `name, cwd` | `Name, Cwd` | same |
| `internal/commands/signer.go:27` | `grant-signer` | no params | no params | same |
| `internal/commands/signer.go:95` | `grant-challenge` | `target` | `Target` | same |
| `internal/commands/signer.go:114` | `grant-signed` | `target, nonce, signature` | `Target, Nonce, Signature` | same |
| `internal/commands/signer.go:142` | `grant-signer-set` | `to, key: null` | `To, Key: nil` | same |
| `internal/commands/signer.go:163` | `grant-signer-set` | `to, key: null` | `To, Key: nil` | same |
| `internal/commands/signer.go:186` | `grant-signer-set` | `to, key` | `To, Key` | same |
| `internal/commands/queue.go:183` | `enqueue` | `enqueuedBy, texts, opts, scope` | `EnqueuedBy, Texts, Opts, Scope{AgentID, PackID, SpaceID}` | same |
| `internal/commands/queue.go:235` | `queue-list` | `history` | `History` | same |
| `internal/commands/queue.go:254` | `queue-edit` | `target, by, text` | `Target, By, Text` | same |
| `internal/commands/queue.go:298` | `queue-take-on` | `target, taker` | `Target, Taker` | same |
| `internal/commands/queue.go:309` | `queue-reap` | `target, by` | `Target, By` | same |
| `internal/commands/queue.go:351` | `queue-intake` | `by, close`, optional `agent`, optional `space` | `By, Close`, optional `Agent`, optional `Space` | same |
| `internal/commands/queue.go:378` | `queue-cancel` | `target, by` | `Target, By` | same |
| `internal/commands/lease.go:46` | `detach` | `target, actor` | `Target, Actor` | same |
| `internal/commands/lease.go:108` | `orphans` | `{}` | empty params | same |
| `internal/commands/lease.go:125` | `adopt` | `actor`, and either `all: true` or `targets` | `Actor`, and either `All: &true` or `Targets` | same |
| `internal/commands/lease.go:184` | `reap` | `target`, optional `actor` | `Target`, optional `Actor` | same |
| `internal/commands/lease.go:193` | `reap-candidates` | `actor` | `Actor` | same |
| `internal/commands/lease.go:240` | `reap` | `dead: true, actor` | `Dead: &true, Actor` | same |
| `internal/commands/grant.go:97` | `grant` | `target, decision: "approve"` | `Target, Decision` | same |
| `internal/commands/grant.go:115` | `grant` | `target, decision: "deny"` | `Target, Decision` | same |
| `internal/commands/grant.go:135` | `grant-test` | `test: null` | `Test: nil` | same |
| `internal/commands/grant.go:194` | `grants` | no params | no params | same |
| `internal/commands/resolve.go:43` | `resolve-lifecycle` | `caller, target` | `Caller, Target` | same; `CALLER` present |
| `internal/commands/resolve.go:68` | `owned-agents` | `caller, live` | `Caller, Live` | same; `CALLER` present |
| `internal/commands/resolve.go:114` | `resolve-target` | `caller, target`, optional true `all`, optional true `crossSpace` | `Caller, Target`, conditionally `All`, `CrossSpace` | same; `CALLER` present |
| `internal/commands/update.go:27` | `update-check` | no params | no params | same |
| `internal/commands/update.go:54` | `update` | `version` | `Version` | same |
| `internal/commands/settings-session.go:71` | `settings-write` | `host, project, base, next` | `Host, Project, Base, Next` | same; governed write |
| `internal/commands/settings-session.go:98` | `settings-read` | optional `host`, optional `project` | optional `Host`, optional `Project` | same; governed call carries caller |
| `internal/commands/machine.go:66` | `harness-catalogues` | `harnesses, host` | `Harnesses, Host` | same |
| `internal/commands/machine.go:73` | `plexers-available` | no params | no params | same |
| `internal/commands/fleet.go:34` | `fleet` | `skipBackends: true` | `SkipBackends: &true` | same |
| `internal/commands/fleet.go:36` | `fleet` | no params | no params | same |
| `internal/commands/clean.go:177` | `clean` | `all`, `worktreesIn` as cwd or null | `All`, `WorktreesIn` | same |
| `internal/commands/agent-read.go:25` | `agent-read` | `caller, key, read` | `Caller, Key, Read` | same; `CALLER` present |
| `internal/commands/orchs.go:26` | `orchs` | `caller` | `Caller` | same; `CALLER` present |
| `internal/commands/orchs.go:67` | `orch-pair` | `caller, orchs` | `Caller, Orchs` | same; `CALLER` present |
| `internal/commands/orchs.go:69` | `orch-unpair` | `caller, orchs` | `Caller, Orchs` | same; `CALLER` present |
| `internal/commands/self.go:38` | `self` | `caller` | `Caller` | same; `CALLER` present |
| `internal/commands/spawn/models.go:29` | `admit-model` | `harness, model, agent` (null for launch) | `Harness, Model, Agent` | same |
| `internal/commands/spawn/models.go:57` | `set-model` | `caller, target, model` | `Caller, Target, Model` | same; `CALLER` present |
| `internal/commands/spawn/index/index.go:75` | `spawn` | resolved `request.params` | `wire.SpawnParams` directly | same |
| `internal/commands/spawn/index/index.go:209` | `tile` | `tab, agent, plexer, cwd`, optional `worktree` | `Tab, Agent, Plexer, Cwd`, optional `Worktree` | same |
| `internal/commands/status/index.go:31` | `capacity` | `{}` | empty params | same |
| `internal/setup/smoke/smoke.go:115` | `agent-closed` | `key` | `Key` | same; governed write |
| `internal/setup/smoke/smoke.go:132` | `agent-wait` | `caller, target, until, timeoutMs` | `Caller, Target, Until, TimeoutMs` | same; `CALLER` present |

`ENTRY`: all compared read/write choices match the TS twin. In particular, `settings-read` and `settings-write` use the governed TS `callDaemon` path and Go `CallDaemon`; `reap-candidates` is a write on both sides; `orch-pair` and `orch-unpair` use read entry points on both sides. `enqueue` uses the direct `rpcCall`/`RpcCall` path on both sides.

The requested `git diff HEAD -- <file>` comparison could not be performed with the available file-only, no-shell tools. The report verifies the current typed params against TypeScript; old map payloads remain unverified.

RESULT: partial
FILES: /home/bryan/orch/go-port/audit/RV1b-typed-calls.md
PARITY ROWS: none
NEEDS: none
OPEN: git diff HEAD comparison unavailable with file-only tools; old map payloads cannot be verified
