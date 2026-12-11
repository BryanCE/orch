$ bun run --parallel --no-exit-on-error check:orch check:web check:garm check:go
check:web  | orch-web check: lint | Found 0 warnings and 0 errors.
check:web  | orch-web check: lint | Finished in 34ms on 102 files with 96 rules using 24 threads.
check:web  | orch-web check: lint | Done in 209ms
check:orch | @bryance/orch check: check:protocol | Done in 354ms
check:orch | @bryance/orch check: check:layers   | check:layers ok: 629 modules, 4 baseline loads left
check:orch | @bryance/orch check: check:layers   | Done in 2.15s
check:web  | orch-web check: tc   | Done in 4.80s
check:web  | orch-web check: Exited with code 0
check:web  | Done in 4.90s
check:orch | @bryance/orch check: check:bridge   | check:bridge OK (3882 files scanned)
check:orch | @bryance/orch check: check:bridge   | Done in 4.85s
check:orch | @bryance/orch check: lint           | Found 0 warnings and 0 errors.
check:orch | @bryance/orch check: lint           | Finished in 5.8s on 961 files with 65 rules using 24 threads.
check:orch | @bryance/orch check: lint           | Done in 6.03s
check:go   | orch-go check: ok  	github.com/BryanCE/orch/packages/orch-go/cmd/orch-status	(cached)
check:go   | orch-go check: ?   	github.com/BryanCE/orch/packages/orch-go/cmd/protogen	[no test files]
check:go   | orch-go check: ok  	github.com/BryanCE/orch/packages/orch-go/internal/client	(cached)
check:go   | orch-go check: ok  	github.com/BryanCE/orch/packages/orch-go/internal/protocol	(cached)
check:go   | orch-go check: ok  	github.com/BryanCE/orch/packages/orch-go/internal/protogen	(cached)
check:go   | orch-go check: Exited with code 0
check:go   | Done in 6.66s
check:orch | @bryance/orch check: tc             | Done in 6.73s
check:garm | garm check: 
check:garm | garm check: running 4 tests
check:garm | garm check: ....
check:garm | garm check: test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.10s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 0 tests
check:garm | garm check: 
check:garm | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 1 test
check:garm | garm check: .
check:garm | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.20s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 1 test
check:garm | garm check: .
check:garm | garm check: test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.18s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 8 tests
check:garm | garm check: ........
check:garm | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.97s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 11 tests
check:garm | garm check: ...........
check:garm | garm check: test result: ok. 11 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 8 tests
check:garm | garm check: ........
check:garm | garm check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.18s
check:garm | garm check: 
check:garm | garm check: 
check:garm | garm check: running 0 tests
check:garm | garm check: 
check:garm | garm check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:garm | garm check: 
check:garm | garm check: $ cargo run --quiet --example facts && cargo run --quiet --example grant_facts && bun ../../scripts/bend.ts laws/PROOF.bend --verdict
check:orch | @bryance/orch check: laws           | ALL PROOFS CHECK
check:orch | @bryance/orch check: laws           | bend 2.0.41 is available: run bend update
check:orch | @bryance/orch check: laws           | Done in 13.88s
check:orch | @bryance/orch check: Exited with code 0
check:orch | Done in 14.01s
check:garm | garm check: ALL PROOFS CHECK
check:garm | garm check: bend 2.0.41 is available: run bend update
check:garm | garm check: Exited with code 0
check:garm | Done in 15.08s
