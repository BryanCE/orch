# presenceOptions.Pid is never set

`internal/agent/presence.go`: `presenceOptions.Pid` (int64) has no caller that sets it, so every presence written through it has pid 0. Find the TypeScript behaviour and set it at the one place the options are built.
