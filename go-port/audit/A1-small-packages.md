# Small Go packages audit

Counts are package directories (distinct importing directories), not importing files. `wc -l` scope excludes tests and generated files. Layer names follow `packages/orch-go/tools/layers/main.go`: client (`commands`, `cli`, `extensions`, `agent`), server (daemon server, store, presence, backends, adapters, and the other listed server entries), or shared when neither applies.

## JOIN

| package | lines | importers (count and names when 3 or fewer) | what it holds | verdict |
|---|---:|---|---|---|
| `internal/session` | 220+ | 1: `internal/adapters` | Pi harness session-file parsing and derived conversation state | JOIN `internal/adapters` — it has one importer and the parsed session concept is used only by that adapter package. Both are server-side. |

## STAYS

| package | lines | importers (count and names when 3 or fewer) | what it holds | verdict |
|---|---:|---|---|---|
| `internal/orchdir` | 31 | 4 | ORCH_DIR validation and default resolution | STAYS: several importers; it is a shared boundary type/conversion used by CLI and server code. |
| `internal/run` | 57 | >3 | injectable process runner and recording fake | STAYS: several importers across client and server; a shared process boundary prevents duplicated process execution policy. |
| `internal/format` | 69 | 3: `internal/commands`, `internal/commands/status`, `internal/hosts/link` | timestamps, ages, and offline-host formatting | STAYS: several importers spanning client and server; shared presentation helpers. |
| `internal/localprocess` | 61 | >3 | validates and identifies processes local to this host | STAYS: server layer; moving it into a client package would violate the layer rule, and multiple server packages import it. |
| `internal/units` | 20 | >3 | shared time, byte, and permission units | STAYS: several importers across client and server; central definitions avoid divergent unit values. |
| `internal/refusal` | 40 | >3 | common command-refusal error shapes and wording | STAYS: several importers across client and server; shared error contract. |
| `internal/text` | 105 | >3 | UTF-16-compatible text helpers and table rendering | STAYS: several importers across client and server; shared text behavior. |
| `internal/retry` | 59 | 5 | policy-driven sync/async retry helpers | STAYS: several importers in distinct server areas; shared retry behavior. |
| `internal/buildstamp` | 25 | 4 | build commit/package stamp values | STAYS: several importers across client and server; shared build metadata. |
