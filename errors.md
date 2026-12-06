$ bun run --parallel --no-exit-on-error check:orch check:web check:guard
check:orch  | @bryance/orch check: check:layers | check:layers ok: 588 modules, 4 baseline loads left
check:orch  | @bryance/orch check: check:layers | Done in 83ms
check:web   | orch-web check: lint | Found 0 warnings and 0 errors.
check:web   | orch-web check: lint | Finished in 48ms on 102 files with 96 rules using 8 threads.
check:web   | orch-web check: lint | Done in 197ms
check:guard | orch-guard check: 
check:guard | orch-guard check: running 0 tests
check:guard | orch-guard check: 
check:guard | orch-guard check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:guard | orch-guard check: 
check:guard | orch-guard check: 
check:guard | orch-guard check: running 0 tests
check:guard | orch-guard check: 
check:guard | orch-guard check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:guard | orch-guard check: 
check:guard | orch-guard check: 
check:guard | orch-guard check: running 8 tests
check:orch  | @bryance/orch check: check:bridge | check:bridge OK (3593 files scanned)
check:orch  | @bryance/orch check: check:bridge | Done in 5.65s
check:guard | orch-guard check: ........
check:guard | orch-guard check: test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 6.27s
check:guard | orch-guard check: 
check:guard | orch-guard check: 
check:guard | orch-guard check: running 2 tests
check:guard | orch-guard check: ..
check:guard | orch-guard check: test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.13s
check:guard | orch-guard check: 
check:guard | orch-guard check: 
check:guard | orch-guard check: running 0 tests
check:guard | orch-guard check: 
check:guard | orch-guard check: test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
check:guard | orch-guard check: 
check:guard | orch-guard check: $ cargo run --quiet --example facts && bend laws/PROOF.bend --verdict
