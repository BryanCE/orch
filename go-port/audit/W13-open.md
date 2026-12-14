# Wave 13

Read `go-port/audit/AGENT-RULES.md` first. Each section is one agent's task.

## V1: the helper-built variants get names (TypeScript only)

The rule is section U of `go-port/audit/W12-open.md`. Three unions build their variants through a
helper, so their variants have no id yet:
- `NOTIFY_EVENT` in `packages/orch/src/protocol/notify.ts` (`eventArm`, `activeEventArm`). Ids:
  `NotifyEventTransition`, `NotifyEventAsking`, `NotifyEventMessage`, `NotifyEventClosed`,
  `NotifyEventHarness`, `NotifyEventTask`, by each arm's `type`.
- `PROMPT_CHANGE` in `packages/orch/src/protocol/shapes/reports.ts`: `PromptChange<Tag>`.
- `SCREEN_CHUNK` in `packages/orch/src/protocol/screen.ts`: `ScreenChunkSnapshot`, `ScreenChunkData`,
  `ScreenChunkEnd`.
At each call of the helper inside the union's list, chain `.meta({ id: "<id>", description: "<one
sentence>" })` as the last call, after any `.strict()` and `.readonly()`. Change no helper, no field
and no tag. Report each id you gave.

## B1: the bridge message is read by its tag (Go only)

`orchd.BridgeMessage` is now a generated union with `Kind() (orchd.BridgeMessageKind, error)` and
`AsDispatch()`, `AsMessage()`, `AsAnswer()`, `AsModel()`, `AsAbort()`, in
`packages/orch-go/internal/orchd/unions.gen.go:492-580`.
- `packages/orch-go/internal/control/links/agent-links.go:25`: delete the `orchjson.Reshape` into an
  anonymous struct. Read the action with `message.Kind()`.
- `packages/orch-go/internal/acp/link.go:224`: delete the `orchjson.Reshape[bridgeMessage]` call and the
  flat `bridgeMessage` struct (about L205). Switch on `delivery.Message.Kind()` with one case per
  `orchd.BridgeMessageKind…` constant and a default that returns an error naming the kind; each case
  reads its variant through its `As…` method and does what the code did for that action.
Delete an import a file no longer uses. Change no behaviour.

## B2: an agent read answers through the generated lookups (Go only)

`packages/orch-go/internal/agent/read.go:422` builds an `orchd.AgentReading` by `orchjson.Reshape` from
a struct of a hand-written lookup. The generated unions now name every part: `orchd.AgentReading` with
`NewAgentReading…` constructors, and the lookups `orchd.AgentResultLookup`, `orchd.AgentTailLookup`,
`orchd.AgentSessionLookup`, `orchd.AgentScreenLookup`, each with `New…Found` and a missing variant
(`orchd.ReadMissing`), in `packages/orch-go/internal/orchd/unions.gen.go`.
- Read the schema first: `AGENT_READING` and the lookups in `packages/orch/src/protocol/shapes/session.ts`.
  The wire shape there is the truth, tag fields included.
- Rewrite `readingValue` and its callers in `read.go` so each reading is built through the generated
  constructors, field by field. Delete the `orchjson.Reshape` call.
- The hand lookup types in `packages/orch-go/internal/types/agent-read.go` (`FoundResultLookup`,
  `MissingResultLookup` and the rest): if `read.go` was their only user, delete them; if another file
  uses one, leave it and list the file:line under OPEN.
Report any field the old struct wrote that the schema does not have, or the reverse, as
`DIFFERS: <field>`.

## J3: the round trips in orchd, read again now that the unions have names (Go only)

The task is section J1 of `go-port/audit/W10-open.md`, for these calls of `orchjson.Reshape[`:
`packages/orch-go/internal/daemon/server/council/council.go` (L44, L71, L252, L443, L727),
`packages/orch-go/internal/daemon/server/events.go` (L25, L84),
`packages/orch-go/internal/daemon/server/replay.go:30`,
`packages/orch-go/internal/daemon/server/control-outcomes.go:29`,
`packages/orch-go/internal/daemon/server/status-report.go` (L40, L472),
`packages/orch-go/internal/daemon/server/handlers/fleet.go:89`,
`packages/orch-go/internal/daemon/server/handlers/drive.go:218`.
The generated unions now have named variants, a `Kind()` method and `New…`/`As…` functions per variant
(`packages/orch-go/internal/orchd/unions.gen.go`), which an earlier pass did not have. A call is
converted when the typed value is built field by field or through those functions. A call is kept only
when one side is a map with no struct form, and then you name the map type and say why it is a map.

## L1: lookup, client code that acts on the machine (you edit nothing but your report)

Write `go-port/audit/L1-client-acts.md`. Read lines 219 and 226 of `go-port/todo.md` and
`docs/rules/layers.md`. For each file:line those two lines name, say what the code does there now
(quote the call), whether a daemon method already does the same thing (name it, from
`packages/orch/src/protocol/methods.ts`), and one of: `MOVE <method>` (the daemon method exists: the
client should call it), `NEW METHOD` (none exists), `ALLOWED <reason>` (the layers rule permits it:
quote the sentence). Then read `packages/orch-go/tools/layers/` for the one baseline load left and say
which import it is, file:line.

## L2: lookup, the Go-only rows (you edit nothing but your report)

Write `go-port/audit/L2-go-only.md`. In `packages/orch-go/parity.tsv` every row whose first column is
`-` is a Go file with no TypeScript pair. For each such row: the Go file, its line count, and one of
`PORTS <ts file>` (it holds code that a TypeScript module under `packages/orch/src/` also holds: name the
module and one function both have), `GENERATED`, `TOOL` (build or check tooling), `PLATFORM` (an
operating-system split of a paired file: name the paired file) or `GO ONLY <reason>`. End with the list
of `PORTS` rows.

## Every task ends with
Do only this. If something does not fit, report it in one line and stop.
Report: RESULT: done | partial | blocked. FILES: each file you changed. PARITY ROWS: rows the lead must
change. NEEDS: `bun run protocol` if a protocol schema changed, or none. OPEN: what you found and left.
