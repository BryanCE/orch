# TD-D: go-port/todo.md lines 151 to 191, settled against the code

| todo line | verdict | evidence, or the remaining change |
|---|---|---|
| 155 `build:go` builds orchd | DONE | `scripts/build-go.ts` builds every `cmd/` directory but `apigen`; `cmd/orchd` exists. |
| 156 `DaemonEntrypoint` | DONE | `internal/daemon/client/process.go:27-34`: `ORCHD_ENTRYPOINT`, else the sibling `orchd` binary with the caller's suffix. |
| 157 plan.md "what a Go orch runs under" | OPEN | `go-port/plan.md:132-134` still says undecided. Rewrite it to the ruling of todo section 10. |
| 158 replacement orchd detaches | DONE | `internal/daemon/server/ownership.go` calls `backends.ConfigureDetached`. |
| 159 first boot | BRYAN | A scratch `ORCH_DIR` with the Go orchd, every read verb, one headless spawn, dispatch, result, close. |
| 160 orchd harness | OPEN | Nothing answers `NOT_PORTED`; no harness runs the TypeScript CLI tests against the Go orchd. |
| 161 interchange test | OPEN | No test stops one orchd and starts the other on the same orch dir. |
| 162 `orchd.lock` holds across languages | PARTIAL | The client reads the lock (`process.go:116-159`). Not confirmed: the Go orchd refusing a held orch dir, and a test of it. |
| 168 help text embedded | OPEN | `cmd/orch/main.go:23-37` reads `help/<name>.md` from the package tree. |
| 169 skills embedded | OPEN | `internal/setup/skills.go:36-37,127-149` copies from `<packageRoot>/skills`. |
| 170 package identity stamped | DONE | `internal/buildstamp`, stamped by `build-go.ts`. |
| 171 bridge bundles embedded | OPEN | `internal/adapters/pi.go:452-456,494-496` reads `dist/extensions/<name>.js` from the package tree; so does the Claude mod read. |
| 172 hook shims are Go commands | DONE | `cmd/orch-claude-hook`, `cmd/orch-codex-notify`; the adapters name the sibling binaries. |
| 173 `orch lock` names the caller's CLI | DONE | `util.OrchEntrypoint` is the sibling `orch` binary; `policy/command-gate.go:111` uses it. |
| 174 `wsl-toast.ps1` embedded | OPEN | `internal/notify/sinks/sinks.go:82-89` resolves it from the package tree. |
| 175 a Go install with no npm | OPEN | The only install is `npm pack` and `npm install -g`. |
| 176 parity tests start bun | DONE | A test-time need; section 17 owns it. |
| 182 socket framing stated | OPEN | The protocol document does not state the newline-delimited framing. |
| 183 presence files | OPEN | No presence record schema is exported. |
| 184 host link | PARTIAL | The greeting is exported. The handshake, the SSH command and the link states are not. |
| 185 garm's JSON protocol | OPEN | No garm request or reply schema; garm publishes none. |
| 186 `--json` output per verb | OPEN | `x-orch-cli` carries commands and flags only. |
| 187 exit codes | OPEN | No table. |
| 188 help files in the catalogue | OPEN | `COMMAND_SPEC` has no help-file field. |
| 189 monitor line grammar | OPEN | `MONITOR_ENTRY.line` is a bare string. |
| 190 `STATUS_BY_CODE` generated | DONE | `internal/protocol/http.go` reads `orchd.StatusByCode` and `orchd.MethodsByCode`. |
| 191 store migrations | DONE | `go-port/plan.md:39` states the SQL files are the spec. |
