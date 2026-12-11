# Every reader and writer of packages/orch/protocol/rpc.schema.json

Question: what reads, writes or names `packages/orch/protocol/rpc.schema.json`?

## Writer

- packages/orch/scripts/protocol/export.ts:27 sets `target` to the schema path.
- packages/orch/scripts/protocol/export.ts:233-235 writes the file. Run `bun run protocol`.

## Package scripts

- packages/orch/package.json:13 `check` runs `check:protocol`.
- packages/orch/package.json:17 `check:protocol` runs `export.ts --check`.
- packages/orch/scripts/protocol/export.ts:227-230 fails when the file differs from the export.
- packages/orch/package.json:18 `protocol` runs `export.ts` and writes the file.
- package.json:27 root `protocol` runs the orch `protocol` script and the orch-go `protocol` script.
- package.json:14 root `check:go` runs the orch-go `check`.
- packages/orch-go/package.json:6 `check` runs `go run ./cmd/protogen -check`.
- packages/orch-go/package.json:7 `protocol` runs `go run ./cmd/protogen`.

## Go code (packages/orch-go)

- packages/orch-go/cmd/protogen/main.go:16 sets the default `-schema` path to `../orch/protocol/rpc.schema.json`.
- packages/orch-go/cmd/protogen/main.go:1 names the file in the command comment.
- packages/orch-go/cmd/protogen/main.go:27 reads the file.
- packages/orch-go/internal/protogen/schema.go:1 names the file in the package comment.
- packages/orch-go/internal/protogen/schema.go:161 names the file in the `Document` comment.
- packages/orch-go/internal/protogen/generate.go:17 decodes the file into `Document`.
- packages/orch-go/internal/protogen/generate.go:88 writes the file name into the generated header.
- packages/orch-go/internal/protocol/rpc_gen.go:1 names the file in the generated header.
- packages/orch-go/internal/protocol/support.go:1-2 names the file in the package comment.

## Tests

- packages/orch-go/internal/protocol/protocol_test.go:22 reads the file.
- packages/orch-go/internal/protocol/protocol_test.go:35 names the file in the failure message.

## Laws

- None. packages/orch/laws/ and packages/orch/scripts/laws/ do not name the file.

## Docs

- one-api/INDEX.md:5 names the file.
- one-api/PLAN.md:4 names the file.
- one-api/PLAN.md:71 names the file.
- one-api/tasks/W0-lookups.md:5 names the file.
- one-api/tasks/W5.md:110 names the file.
- None under docs/, learnings/, packages/orch/help/ or packages/orch/skills/.

## Package `files` list

- None. packages/orch/package.json:63-70 has no `protocol/` entry, so the file is not published.

## Web and other clients

- None. packages/web/ does not name the file.

## Document fields read by protogen

Each field of `Document` (packages/orch-go/internal/protogen/schema.go:162-167):

- `Constants` (schema.go:163) is read at generate.go:102, 103, 114, 115 and 126.
- `Methods` (schema.go:164) is read at generate.go:70 and 553.
- `Lines` (schema.go:165) is read at generate.go:539.
- `Defs` (`$defs`, schema.go:166) is read at generate.go:62, 79 and 484.

## Go files that import internal/protocol

- packages/orch-go/cmd/orch-status/main.go:15
- packages/orch-go/cmd/orch-status/main_test.go:11
- packages/orch-go/internal/client/client.go:19
- packages/orch-go/internal/client/client_test.go:17

Note: `internal/protocol` reads the file only through `protogen` (protocol_test.go:22). The four importers above use the generated types and do not read the file.
