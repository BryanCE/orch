# Named ids: fix the type errors of the retype

A script changed each struct field, parameter and result named like an id (agentID, taskID, holderID, plexerID, harnessID ...)
from `string` to its named type: `types.AgentId`, `types.TaskId`, `types.DispatchId`, `types.SpaceId`, `types.PackId`,
`types.OrchId`, `types.QuestionId`, `types.SessionId`, `types.DeliveryId`, `types.CorrelationId`, `types.RequestId`,
`types.CouncilId`, `types.AdapterId`, `types.BackendId` (all in packages/orch-go/internal/types), and `orchd.HostId`.
The Go module no longer type checks. Your job: make your dirs type check.

The error list of your dirs: `bash go-port/factory/programs/named-ids/errs.sh <your dirs>` (run from the repo root; it takes about 20 seconds).
Run it, fix every error in your dirs, run it again, until it prints `errors in these dirs: 0`.
New errors can show up in your dirs while other agents fix theirs: fix those too.

How to fix (in this order of preference):
1. The named type travels: give the local variable, parameter, result, struct field or map key the named type
   (`map[types.AgentId]X`, `func f(agentID types.AgentId)`, `var key types.AgentId`). A function in your dirs whose
   parameter is an id takes the named type.
2. A redundant conversion goes: `string(agentID)` passed where `types.AgentId` is wanted becomes `agentID`;
   `types.AgentId(x)` where x is already that type becomes `x`.
3. At a text edge only, convert: SQL statement arguments, `fmt` text, the generated wire structs in
   `internal/orchd/orchd.gen.go` (their fields stay `string`; never edit that file), environment variables, file paths,
   log text. There: `string(id)` going out, `types.AgentId(s)` coming in from a row, env, flag or wire field.
4. A test helper value such as `parity.Arg[string](t, call, 0)` passed as an id becomes `types.AgentId(parity.Arg[string](t, call, 0))`.
5. A field that a script made an id but that holds text (a message, a label, a command line), goes back to `string`.
   Example: `message := fmt.Sprintf(...)` that the compiler infers as AdapterId because of `harnessID +`: write `string(harnessID)` inside the text.

Never: edit a file outside your dirs, edit a `*.gen.go` file, add a new type, add an alias, add a helper function for a conversion,
add `//nolint`, or change behaviour. Keep each file gofmt clean.

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <dirs>, errors 0", "pending: <dirs>, errors only from another dir's code: <one example>", or "blocked: <exact error>".

## T1 store
Your dirs: internal/store

## T2 registration presence queue
Your dirs: internal/store/registration internal/presence internal/queue

## T3 handlers
Your dirs: internal/daemon/server/handlers internal/daemon/server/handlers/self internal/daemon/server/handlers/table

## T4 server
Your dirs: internal/daemon/server

## T5 server parts
Your dirs: internal/daemon/server/doctor internal/daemon/server/council internal/daemon/server/spawn internal/daemon/server/spawn/project internal/daemon/server/spawn/index internal/daemon/server/spawn/admission internal/daemon/server/launch internal/daemon/server/tabs internal/daemon/server/orchd

## T6 agent policy
Your dirs: internal/agent internal/policy internal/policy/authority internal/entities internal/processplace internal/identity/self internal/grants/registry

## T7 commands setup shared
Your dirs: internal/commands internal/commands/control internal/commands/spawn/index internal/commands/verbs internal/commands/index internal/control/dispatch internal/control/links internal/setup internal/setup/composition internal/shared internal/shared/session internal/adapters internal/acp

## T3a handlers part A
Your files and dirs: internal/daemon/server/handlers/lifecycle.go internal/daemon/server/handlers/write.go internal/daemon/server/handlers/write_test.go internal/daemon/server/handlers/write_store_test.go internal/daemon/server/handlers/write_parity_test.go internal/daemon/server/handlers/self internal/daemon/server/handlers/table

## T3b handlers part B
Your files: internal/daemon/server/handlers/adopt.go internal/daemon/server/handlers/adopt_parity_test.go internal/daemon/server/handlers/adopt_test.go internal/daemon/server/handlers/chained.go internal/daemon/server/handlers/chained_test.go internal/daemon/server/handlers/clean.go internal/daemon/server/handlers/clean_test.go internal/daemon/server/handlers/close.go internal/daemon/server/handlers/close_parity_test.go internal/daemon/server/handlers/close_test.go internal/daemon/server/handlers/command-lock.go internal/daemon/server/handlers/command-lock_parity_test.go internal/daemon/server/handlers/command-lock_test.go internal/daemon/server/handlers/drive.go internal/daemon/server/handlers/drive_parity_test.go internal/daemon/server/handlers/drive_test.go internal/daemon/server/handlers/export_test.go internal/daemon/server/handlers/fleet.go internal/daemon/server/handlers/fleet_parity_test.go internal/daemon/server/handlers/fleet_test.go internal/daemon/server/handlers/grant-linked.go internal/daemon/server/handlers/grant-linked_parity_test.go internal/daemon/server/handlers/grant-linked_test.go internal/daemon/server/handlers/grant-signer.go internal/daemon/server/handlers/grant-signer_parity_test.go internal/daemon/server/handlers/grant-signer_test.go internal/daemon/server/handlers/grant.go internal/daemon/server/handlers/grant_parity_test.go internal/daemon/server/handlers/grant_test.go internal/daemon/server/handlers/harness.go internal/daemon/server/handlers/harness_parity_test.go internal/daemon/server/handlers/harness_test.go internal/daemon/server/handlers/host-add.go internal/daemon/server/handlers/host-add_parity_test.go internal/daemon/server/handlers/host-add_test.go internal/daemon/server/handlers/host.go internal/daemon/server/handlers/host_parity_test.go internal/daemon/server/handlers/host_test.go internal/daemon/server/handlers/lease.go internal/daemon/server/handlers/lease_parity_test.go internal/daemon/server/handlers/lease_test.go internal/daemon/server/handlers/lifecycle_parity_test.go internal/daemon/server/handlers/lifecycle_test.go internal/daemon/server/handlers/machine.go internal/daemon/server/handlers/machine_parity_test.go internal/daemon/server/handlers/machine_test.go internal/daemon/server/handlers/owned.go internal/daemon/server/handlers/owned_parity_test.go internal/daemon/server/handlers/pane.go internal/daemon/server/handlers/pane_parity_test.go internal/daemon/server/handlers/pane_test.go internal/daemon/server/handlers/peer.go internal/daemon/server/handlers/peer_parity_test.go internal/daemon/server/handlers/peer_test.go internal/daemon/server/handlers/queue.go internal/daemon/server/handlers/queue_test.go internal/daemon/server/handlers/relaunch.go internal/daemon/server/handlers/relaunch_parity_test.go internal/daemon/server/handlers/relaunch_test.go internal/daemon/server/handlers/resolve.go internal/daemon/server/handlers/resolve_parity_test.go internal/daemon/server/handlers/restart-form.go internal/daemon/server/handlers/restart-form_parity_test.go internal/daemon/server/handlers/restart-form_test.go internal/daemon/server/handlers/review.go internal/daemon/server/handlers/review_parity_test.go internal/daemon/server/handlers/review_test.go internal/daemon/server/handlers/role-cover.go internal/daemon/server/handlers/role-cover_parity_test.go internal/daemon/server/handlers/role-cover_test.go internal/daemon/server/handlers/screen.go internal/daemon/server/handlers/screen_parity_test.go internal/daemon/server/handlers/screen_test.go internal/daemon/server/handlers/settings.go internal/daemon/server/handlers/settings_parity_test.go internal/daemon/server/handlers/settings_test.go internal/daemon/server/handlers/space.go internal/daemon/server/handlers/space_parity_test.go internal/daemon/server/handlers/space_test.go internal/daemon/server/handlers/status.go internal/daemon/server/handlers/status_parity_test.go internal/daemon/server/handlers/status_test.go internal/daemon/server/handlers/streams.go internal/daemon/server/handlers/streams_parity_test.go internal/daemon/server/handlers/streams_test.go internal/daemon/server/handlers/tool-gate.go internal/daemon/server/handlers/tool-gate_parity_test.go internal/daemon/server/handlers/tool-gate_test.go internal/daemon/server/handlers/wait.go internal/daemon/server/handlers/wait_parity_test.go internal/daemon/server/handlers/wait_test.go 
