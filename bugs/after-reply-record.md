# TestAfterReplyRunsWhenItsRecordRuns: a run record still reports work

`internal/daemon/server/rpc_test.go:44`: after `record.run()`, `record.written()` is not nil, so a record that ran its work still reports work to run. Find the `afterReplyRecord` change that stopped clearing the work.
