| importing file:line | symbol used | declared at | kind | function reaches store, starts process, or opens file |
|---|---|---|---|---|
| `packages/orch-go/internal/commands/agent-read.go:43` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/attach.go:155` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/control/control.go:139` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/daemon.go:114` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/lifecycle/close/close.go:157` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/lifecycle/close/close.go:189` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/lifecycle/index.go:66` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/orchs.go:30` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/orchs.go:67` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/resolve.go:53` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/resolve.go:78` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/resolve.go:117` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/runs.go:122` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/self.go:39` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/self.go:40` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/events.go:593` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/host.go:268` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/host.go:300` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/host.go:424` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/results.go:61` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/verbs/results.go:252` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/whoami.go:36` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:102` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:121` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:144` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:154` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:156` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami.go:171` | `CallerCredential` | `packages/orch-go/internal/identity/credential.go:27` | function | no |
| `packages/orch-go/internal/commands/whoami_test.go:11` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami_test.go:14` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami_test.go:23` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |
| `packages/orch-go/internal/commands/whoami_test.go:60` | `CallerCredentialData` | `packages/orch-go/internal/identity/credential.go:12` | type | — |

TypeScript parity/import counterparts for importing source files:
- `packages/orch-go/internal/commands/agent-read.go` ports `packages/orch/src/commands/agent-read.ts`; matching import `packages/orch/src/commands/agent-read.ts:3`; not `import type`.
- `packages/orch-go/internal/commands/attach.go` ports `packages/orch/src/commands/attach.ts`; matching import `packages/orch/src/commands/attach.ts:13`; not `import type`.
- `packages/orch-go/internal/commands/control/control.go` ports `packages/orch/src/commands/control.ts`; matching import `packages/orch/src/commands/control.ts:20`; not `import type`.
- `packages/orch-go/internal/commands/daemon.go` ports `packages/orch/src/commands/daemon.ts`; matching import `packages/orch/src/commands/daemon.ts:33`; not `import type`.
- `packages/orch-go/internal/commands/lifecycle/close/close.go` ports `packages/orch/src/commands/lifecycle/close.ts`; matching import `packages/orch/src/commands/lifecycle/close.ts:7`; not `import type`.
- `packages/orch-go/internal/commands/lifecycle/index.go` ports `packages/orch/src/commands/lifecycle/index.ts`; matching import `packages/orch/src/commands/lifecycle/index.ts:2`; not `import type`.
- `packages/orch-go/internal/commands/orchs.go` ports `packages/orch/src/commands/orchs.ts`; matching import `packages/orch/src/commands/orchs.ts:3`; not `import type`.
- `packages/orch-go/internal/commands/resolve.go` ports `packages/orch/src/commands/resolve.ts`; matching import `packages/orch/src/commands/resolve.ts:3`; not `import type`.
- `packages/orch-go/internal/commands/runs.go` ports `packages/orch/src/commands/runs.ts`; matching import `packages/orch/src/commands/runs.ts:7`; not `import type`.
- `packages/orch-go/internal/commands/self.go` ports `packages/orch/src/commands/self.ts`; matching import `packages/orch/src/commands/self.ts:5`; not `import type`.
- `packages/orch-go/internal/commands/verbs/events.go` ports `packages/orch/src/commands/events.ts`; matching import `packages/orch/src/commands/events.ts:6`; not `import type`.
- `packages/orch-go/internal/commands/verbs/host.go` ports `packages/orch/src/commands/host.ts`; matching import `packages/orch/src/commands/host.ts:19`; not `import type`.
- `packages/orch-go/internal/commands/verbs/results.go` ports `packages/orch/src/commands/results.ts`; matching import `packages/orch/src/commands/results.ts:6`; not `import type`.
- `packages/orch-go/internal/commands/whoami.go` ports `packages/orch/src/commands/whoami.ts`; matching import `packages/orch/src/commands/whoami.ts:2`; not `import type`.
- `packages/orch-go/internal/commands/whoami_test.go` has no Go-to-TypeScript parity entry.

Not checked: none.
