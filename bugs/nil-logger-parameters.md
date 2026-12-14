# Tests pass a nil logger

`DeliverTaskResult(..., nil)` and `SweepExpiredRows(..., nil)` in tests pass a nil logger, and the code checks `logger != nil`. The logger is a required dependency: make it required and give tests `logtest.NewRecorder()`.
