# grants-cross-host  (plan: grants-cross-host/PLAN.md)

## Wave 1: tasks/W1.md  (settings through orchd)
- T1  src/settings/shell/{state,save,prompt,models}.ts, test/settings-shell.test.ts   editor async save
- T2  src/settings/shell/{edit,repair-screen,index}.ts, src/settings/defects.ts       browse keys queue; repair reads the copy
- T3  src/commands/settings.ts                                                        orch settings on a SettingsSession
- T4  src/commands/registry.ts, src/commands/host.ts                                  --host flag; host add through orchd
- T5  test/settings-edits.test.ts, test/settings-write-rpc.test.ts                    tests

## CHECKPOINT 1
verify: bun check; the settings-*, commands-hosts test files
