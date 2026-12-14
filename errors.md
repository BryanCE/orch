$ bun run --parallel --no-exit-on-error check:orch check:web check:garm check:go fallow:dupes
fallow:dupes | loaded config: C:\dev\personal\orch\.fallowrc.json
check:web    | orch-web check: lint | Found 0 warnings and 0 errors.
check:web    | orch-web check: lint | Finished in 91ms on 102 files with 96 rules using 24 threads.
check:web    | orch-web check: lint | Done in 282ms
check:orch   | @bryance/orch check: check:protocol     | Done in 3.18s
check:orch   | @bryance/orch check: check:layers       | check:layers ok: 655 modules, 4 baseline loads left
check:orch   | @bryance/orch check: check:timers       | check:timers ok: 0 timers left to replace, 93 kept with a reason
check:orch   | @bryance/orch check: check:layers       | Done in 3.93s
check:orch   | @bryance/orch check: check:timers       | Done in 4.00s
fallow:dupes | Comparing against duplication baseline: .fallow-dupes-baseline.json
fallow:dupes | note: skipped 387 files matching default duplicates ignores
fallow:dupes |   (--explain-skipped for the list)
fallow:dupes | 
fallow:dupes | Γ£ô No code duplication found (6.67s)
fallow:dupes | Done in 7.02s
check:web    | orch-web check: tc   | Done in 8.94s
check:web    | orch-web check: Exited with code 0
check:web    | Done in 9.08s
check:go     | orch-go check: check:parity ok: 563 rows, 489 pairs, 2 baseline entries left
check:go     | orch-go check: check:timers ok: 0 timers left to replace, 93 kept with a reason
check:orch   | @bryance/orch check: check:bridge       | check:bridge OK (4588 files scanned)
check:orch   | @bryance/orch check: check:bridge       | Done in 15.13s
check:orch   | @bryance/orch check: check:parity       | check:parity ok: 563 rows, 489 pairs, 2 baseline entries left
check:orch   | @bryance/orch check: check:parity       | Done in 16.78s
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/backends/headless/index.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/backends/orca/cli.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/bridge-bundles/metadata.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/cli/doc.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/machine.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/prompt-file.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/settings-session.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/setup.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/whoami.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/council/layout.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/council/prompt.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/process.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/reach.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/runtime-files.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/socket.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/wire.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/server/notifier-probe.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/grants/garm.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/host.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/authorize.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/keys.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/ssh.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/local-process.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/log.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/ding.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/remediation.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/sinks.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/policy/read-only.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/policy/space.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/services.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/shared/home.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/types/pty.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/worktrees/registry.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/worktrees/worktrunk.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | Exited with code 1
check:go     | orch-go check: go: downloading github.com/getkin/kin-openapi v0.153.0
check:go     | orch-go check: go: downloading github.com/oapi-codegen/oapi-codegen/v2 v2.9.0
check:go     | orch-go check: go: downloading github.com/oapi-codegen/runtime v1.10.0
check:go     | orch-go check: go: downloading github.com/fsnotify/fsnotify v1.10.1
check:go     | orch-go check: go: downloading modernc.org/sqlite v1.64.0
check:go     | orch-go check: go: downloading tuios.dev/vt v0.3.3
check:go     | orch-go check: go: downloading github.com/apapsch/go-jsonmerge/v2 v2.0.0
check:orch   | @bryance/orch check: lint               | Found 0 warnings and 0 errors.
check:orch   | @bryance/orch check: lint               | Finished in 18.8s on 1532 files with 65 rules using 24 threads.
check:orch   | @bryance/orch check: lint               | Done in 19.01s
check:orch   | @bryance/orch check: tc                 | Done in 19.01s
check:go     | orch-go check: go: downloading github.com/theory/jsonpath v0.12.3
check:go     | orch-go check: go: downloading github.com/oasdiff/yaml v0.1.3
check:go     | orch-go check: go: downloading golang.org/x/mod v0.43.0
check:go     | orch-go check: go: downloading golang.org/x/tools v0.53.0
check:go     | orch-go check: go: downloading github.com/oasdiff/yaml3 v0.0.16
check:go     | orch-go check: go: downloading github.com/charmbracelet/ultraviolet v0.0.0-20261125122737-8ed499892fb4
check:go     | orch-go check: go: downloading github.com/charmbracelet/x/ansi v0.12.0
check:go     | orch-go check: go: downloading tuios.dev/progstatus v0.1.0
check:go     | orch-go check: go: downloading github.com/go-openapi/jsonpointer v1.0.2
check:go     | orch-go check: go: downloading go.yaml.in/yaml/v4 v4.0.0
check:go     | orch-go check: go: downloading github.com/mattn/go-runewidth v0.0.30
check:go     | orch-go check: go: downloading github.com/lucasb-eyer/go-colorful v1.4.1
check:go     | orch-go check: go: downloading github.com/clipperhouse/uax29/v2 v2.7.0
check:go     | orch-go check: go: downloading github.com/clipperhouse/displaywidth v0.11.0
check:go     | orch-go check: go: downloading github.com/charmbracelet/x/term v0.2.2
check:go     | orch-go check: go: downloading github.com/xo/terminfo v1.0.0
check:go     | orch-go check: go: downloading github.com/charmbracelet/colorprofile v0.4.3
check:go     | orch-go check: go: downloading github.com/muesli/cancelreader v0.2.2
check:go     | orch-go check: go: downloading github.com/rivo/uniseg v0.4.7
check:go     | orch-go check: go: downloading github.com/charmbracelet/x/windows v0.2.2
check:go     | orch-go check: go: downloading modernc.org/libc v1.80.1
check:garm   | garm check: 
check:garm   | garm check: running 4 tests
check:garm   | garm check: ....
check:garm   | garm check: test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.10s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 0 tests
check:garm   | garm check: 
check:garm   | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 1 test
check:garm   | garm check: .
check:garm   | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.24s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 1 test
check:garm   | garm check: .
check:garm   | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.08s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 8 tests
check:garm   | garm check: ........
check:garm   | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 1.37s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 11 tests
check:garm   | garm check: ...........
check:garm   | garm check: test result: ok. 11 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 8 tests
check:garm   | garm check: ........
check:garm   | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.17s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 0 tests
check:garm   | garm check: 
check:garm   | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:garm   | garm check: $ cargo run --quiet --example facts && cargo run --quiet --example grant_facts && bun ../../scripts/bend.ts laws/PROOF.bend --verdict
check:orch   | @bryance/orch check: laws               | ALL PROOFS CHECK
check:orch   | @bryance/orch check: laws               | bend 2.0.41 is available: run bend update
check:orch   | @bryance/orch check: laws               | Done in 28.71s
check:orch   | @bryance/orch check: Exited with code 1
check:orch   | Exited with code 1
check:garm   | garm check: ALL PROOFS CHECK
check:garm   | garm check: bend 2.0.41 is available: run bend update
check:garm   | garm check: Exited with code 0
check:garm   | Done in 33.71s
check:go     | orch-go check: check:layers ok: 607 files, 1 baseline loads left
check:go     | orch-go check: check:seams ok: every command writes through commands.Stdout
check:go     | orch-go check: apigen: internal\assets\skills\orch\evals\results\2026-10-13T17-01-32-913Z\aggregate-result.json does not match ../orch; run `bun run protocol`
check:go     | orch-go check: exit status 1
check:go     | orch-go check: Exited with code 1
check:go     | Exited with code 1
error: script "check" exited with code 1
