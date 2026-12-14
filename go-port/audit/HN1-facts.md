# HN1: TypeScript test orchd access

## Helpers

- `serveDaemon` (`packages/orch/test/helpers/daemon-state.ts:22`) starts the production RPC server in-process with the real handler table. The test's `Services.orchDir` selects the server socket path; the CLI under test receives the same orch directory through its test environment.
- `servedServices` (`packages/orch/test/helpers/daemon-state.ts:32`) creates test services and starts that same in-process server, recording it for test cleanup. The passed `TestServicesOptions.orchDir` selects the socket path.
- `serveFileDaemon` (`packages/orch/test/helpers/daemon-state.ts:40`) starts the real handler table backed by `createServices` reading settings from the provided orch directory, in-process. It records the server in the supplied `servers` list.
- `idleDaemonState` (`packages/orch/test/helpers/daemon-state.ts:46`) creates daemon state without booting a server, loop, or timers; callers can pass it to server handlers or test code directly. The `directory` argument is the orch directory.
- `startFarOrchd` (`packages/orch/test/helpers/far-orchd.ts:58`) starts another in-process RPC server as a linked host, using a temporary orch directory and the real RPC server with selected peer handlers. It returns that directory and provides a link spawner whose dial function calls `connectDaemon` with it (`far-orchd.ts:94`).

The helpers that start or connect an orchd are `serveDaemon`, `servedServices`, `serveFileDaemon`, and `startFarOrchd`; `idleDaemonState` constructs state but starts no server. These helpers run the TypeScript implementation in the test process, not a daemon binary child process. Their server address derives from the orch directory passed to `startRpcServer`.

## Test-use counts

Not checked: complete helper-use counts and three examples for each helper. The search identified uses of `idleDaemonState` in `cross-pack-result-delivery.test.ts:17`, `restart-form.test.ts:25`, and `attach-screen.test.ts:18`; `serveFileDaemon` in `settings-thinking.test.ts:12`; `startFarOrchd` in `attach-screen.test.ts:20`, `hosts-link.test.ts:8`, and `acp-far.test.ts:23`; and `testDaemonServices` in `dispatch-channel-first.test.ts:11`, `restart-form.test.ts:29`, and `launch-model-gate.test.ts:10`.

## Replacing the orchd for tests

The helper most evident across tests is `idleDaemonState`, but it starts no orchd. The server-starting helper `serveDaemon` accepts `Services | DaemonServices`; `services.orchDir` determines the socket. To replace the TypeScript daemon with another executable, tests would need a helper that starts that executable and arranges for the CLI's orch directory/socket configuration to point to its server. The current helper starts the server by directly calling the imported TypeScript `startRpcServer` (`daemon-state.ts:11,24`), and builds handlers from TypeScript `rpcHandlers` (`daemon-state.ts:10,24`). `startFarOrchd` likewise calls TypeScript `startRpcServer` directly (`far-orchd.ts:2,100`).

## Go parity runner

`packages/orch-go/internal/parity/parity.go:26` runs `bun <script> <args...>` as a child process, with working directory `packages/orch` (`parity.go:31`). It finds the Go module root by walking upward from the current working directory until it finds `go.mod` (`parity.go:44-56`), then resolves the TypeScript script relative to the `packages/orch` working directory.

## Unknown RPC method

- TypeScript: `packages/orch/src/protocol/codec.ts:70` returns code `METHOD_NOT_FOUND` and text `Unknown method: ${method}` when `isRpcMethod(method)` is false.
- Go: `packages/orch-go/internal/protocol/wire/codec.go:190` returns code `METHOD_NOT_FOUND` and text `Unknown method: <method>` when `IsRPCMethodName(method)` is false.
- The response text and error code match.
