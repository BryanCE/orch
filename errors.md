$ bun run --parallel --no-exit-on-error check:orch check:web check:garm check:go fallow:dupes
fallow:dupes | loaded config: C:\dev\personal\orch\.fallowrc.json
check:web    | orch-web check: lint | Found 0 warnings and 0 errors.
check:web    | orch-web check: lint | Finished in 159ms on 102 files with 96 rules using 24 threads.
check:web    | orch-web check: lint | Done in 327ms
check:orch   | @bryance/orch check: check:protocol     | Done in 2.30s
check:orch   | @bryance/orch check: check:timers       | check:timers FAIL packages/orch-go/internal/backends/tool-exec.go: 0 sleep, timers-allowed.json keeps 1: the timer is gone; lower or delete the entry. The kept list only shrinks.
check:orch   | @bryance/orch check: check:timers       | check:timers FAIL packages/orch-go/internal/backends/tool-exec.go: 0 time.Sleep, timers-allowed.json keeps 1: the timer is gone; lower or delete the entry. The kept list only shrinks.
check:orch   | @bryance/orch check: check:timers       | check:timers FAIL packages/orch-go/internal/processidentity/process-identity.go: 0 context.WithTimeout, timers-allowed.json keeps 1: the timer is gone; lower or delete the entry. The kept list only shrinks.
check:orch   | @bryance/orch check: check:timers       | Exited with code 1
fallow:dupes | Comparing against duplication baseline: .fallow-dupes-baseline.json
fallow:dupes | note: skipped 388 files matching default duplicates ignores
fallow:dupes |   (--explain-skipped for the list)
fallow:dupes | 
fallow:dupes | Γ£ô No code duplication found (5.22s)
fallow:dupes | Done in 5.55s
check:web    | orch-web check: tc   | Done in 10.13s
check:web    | orch-web check: Exited with code 0
check:web    | Done in 10.32s
check:orch   | @bryance/orch check: check:layers       | check:layers ok: 654 modules, 4 baseline loads left
check:orch   | @bryance/orch check: check:layers       | Done in 15.47s
check:orch   | @bryance/orch check: check:parity       | check:parity ok: 567 rows, 479 pairs, 2 baseline entries left
check:orch   | @bryance/orch check: check:parity       | Done in 16.79s
check:orch   | @bryance/orch check: check:bridge       | check:bridge OK (4581 files scanned)
check:orch   | @bryance/orch check: tc                 | Done in 16.98s
check:orch   | @bryance/orch check: check:bridge       | Done in 17.04s
check:garm   | garm check: 
check:garm   | garm check: running 4 tests
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/backends/headless/index.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/backends/orca/cli.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/bridge-bundles/metadata.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/cli/doc.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/machine.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/prompt-file.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/settings-session.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/commands/setup.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/council/layout.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/council/prompt.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/process.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/reach.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/runtime-files.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/socket.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/client/wire.ts: differs from what the script prints. Run bun run parity:cases
check:garm   | garm check: ....
check:garm   | garm check: test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.11s
check:garm   | garm check: 
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/daemon/server/notifier-probe.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/grants/garm.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/host.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/authorize.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/keys.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/hosts/ssh.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/log.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/ding.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/remediation.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/notify/sinks.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/policy/read-only.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/policy/space.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/services.ts: differs from what the script prints. Run bun run parity:cases
check:garm   | garm check: 
check:garm   | garm check: running 0 tests
check:garm   | garm check: 
check:garm   | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/shared/home.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/worktrees/registry.ts: differs from what the script prints. Run bun run parity:cases
check:orch   | @bryance/orch check: check:parity-cases | parity-cases FAIL scripts/parity/worktrees/worktrunk.ts: differs from what the script prints. Run bun run parity:cases
check:garm   | garm check: 
check:garm   | garm check: running 1 test
check:orch   | @bryance/orch check: check:parity-cases | Exited with code 1
check:garm   | garm check: .
check:garm   | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.29s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 1 test
check:garm   | garm check: .
check:garm   | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.11s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 8 tests
check:go     | orch-go check: check: FAIL  vet           14.3s
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/backends
check:go     | orch-go check: internal\backends\tool-exec.go:138:89: undefined: SleepMs
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/processplace
check:go     | orch-go check: # [github.com/BryanCE/orch/packages/orch-go/internal/processplace]
check:go     | orch-go check: vet.exe: internal\processplace\process-place_test.go:23:95: undefined: Placer
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/backends
check:go     | orch-go check: # [github.com/BryanCE/orch/packages/orch-go/internal/backends]
check:go     | orch-go check: vet.exe: internal\backends\tool-exec.go:138:89: undefined: SleepMs
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/policy/authority
check:go     | orch-go check: internal\policy\authority\orphan.go:5:2: "github.com/BryanCE/orch/packages/orch-go/internal/processidentity" imported and not used
check:go     | orch-go check: # github.com/BryanCE/orch/packages/orch-go/internal/policy/authority
check:go     | orch-go check: # [github.com/BryanCE/orch/packages/orch-go/internal/policy/authority]
check:go     | orch-go check: vet.exe: internal\policy\authority\orphan_test.go:32:30: undefined: testprobe
check:go     | orch-go check: check NEXT: make the module compile. Fix the errors above, then run the check again. Nothing else is work.
check:go     | orch-go check: exit status 1
check:go     | orch-go check: Exited with code 1
check:go     | Exited with code 1
check:orch   | @bryance/orch check: lint               | Found 0 warnings and 0 errors.
check:orch   | @bryance/orch check: lint               | Finished in 19.5s on 1533 files with 65 rules using 24 threads.
check:garm   | garm check: ........
check:garm   | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 1.50s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 11 tests
check:orch   | @bryance/orch check: lint               | Done in 19.70s
check:garm   | garm check: ...........
check:garm   | garm check: test result: ok. 11 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 8 tests
check:garm   | garm check: ........
check:garm   | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.35s
check:garm   | garm check: 
check:garm   | garm check: 
check:garm   | garm check: running 0 tests
check:garm   | garm check: 
check:garm   | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm   | garm check: 
check:garm   | garm check: $ cargo run --quiet --example facts && cargo run --quiet --example grant_facts && bun ../../scripts/bend.ts laws/PROOF.bend --verdict
check:orch   | @bryance/orch check: laws               | ALL PROOFS CHECK
check:orch   | @bryance/orch check: laws               | bend 2.0.41 is available: run bend update
check:orch   | @bryance/orch check: laws               | Done in 24.41s
check:orch   | @bryance/orch check: Exited with code 1
check:orch   | Exited with code 1
check:garm   | garm check: ALL PROOFS CHECK
check:garm   | garm check: bend 2.0.41 is available: run bend update
check:garm   | garm check: Exited with code 0
check:garm   | Done in 25.41s
error: script "check" exited with code 1
