Read first: packages/orch-go/internal/orchd/constants.gen.go, packages/orch-go/internal/client/client.go, packages/orch-go/cmd/orch-status/main.go. Goal: Go talks to orchd only through the client apigen generates in internal/orchd; the protogen-era packages go.

## G1 Go dials orchd through the generated client
Create packages/orch-go/internal/daemon/dial.go:
```go
// Package daemon dials the orchd that holds an orch dir and hands back the client apigen
// generates from orchd's OpenAPI document.
package daemon

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// baseURL is the server every request names. The transport dials orchd's socket or port, so the
// host part is never resolved.
const baseURL = "http://orchd"

// Dir is the orch dir: $ORCH_DIR when it is set, else ~/.orch.
func Dir(getenv func(string) string) (string, error) {
	if dir := getenv(orchd.OrchHomeEnv); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, orchd.OrchHomeDirectory), nil
}

// endpoint is where orchd listens: its unix socket when one exists, else the TCP port it wrote.
func endpoint(orchDir string) (network, address string, err error) {
	socket := filepath.Join(orchDir, orchd.DaemonFilesSocket)
	if _, err := os.Stat(socket); err == nil {
		return "unix", socket, nil
	} else if !os.IsNotExist(err) {
		return "", "", fmt.Errorf("stat %s: %w", socket, err)
	}
	portPath := filepath.Join(orchDir, orchd.DaemonFilesPort)
	portBytes, err := os.ReadFile(portPath)
	if err != nil {
		return "", "", fmt.Errorf("read %s: %w", portPath, err)
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(portBytes)))
	if err != nil || port < 1 || port > 65535 {
		return "", "", fmt.Errorf("invalid port in %s", portPath)
	}
	return "tcp", net.JoinHostPort(orchd.NetworkLoopbackHost, strconv.Itoa(port)), nil
}

// token is the bearer token orchd wrote, or "" when it wrote none.
func token(orchDir string) (string, error) {
	path := filepath.Join(orchDir, orchd.DaemonFilesToken)
	data, err := os.ReadFile(path)
	if err == nil {
		return strings.TrimSpace(string(data)), nil
	}
	if os.IsNotExist(err) {
		return "", nil
	}
	return "", fmt.Errorf("read %s: %w", path, err)
}

// Client is a client for the orchd that holds orchDir, with orchd's token on every request.
func Client(orchDir string, timeout time.Duration) (*orchd.ClientWithResponses, error) {
	network, address, err := endpoint(orchDir)
	if err != nil {
		return nil, err
	}
	bearer, err := token(orchDir)
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}}
	return orchd.NewClientWithResponses(baseURL,
		orchd.WithHTTPClient(&http.Client{Transport: transport, Timeout: timeout}),
		orchd.WithRequestEditorFn(func(_ context.Context, request *http.Request) error {
			if bearer != "" {
				request.Header.Set("Authorization", "Bearer "+bearer)
			}
			return nil
		}))
}
```
Create packages/orch-go/internal/daemon/dial_test.go, package daemon. A helper `serve(t, orchDir, handler)` listens on `net.Listen("unix", filepath.Join(orchDir, orchd.DaemonFilesSocket))` and serves `&http.Server{Handler: handler}`, closed in t.Cleanup. Tests:
1. `TestClientSendsTheToken`: write "secret\n" to orchd.DaemonFilesToken in t.TempDir(); the handler records `r.Header.Get("Authorization")` and answers `{"pid":42}` with Content-Type application/json; call `DaemonStatusWithResponse(context.Background())`; want the header `Bearer secret` and `JSON200.Pid == 42`.
2. `TestClientWithNoTokenSendsNone`: no token file; the recorded header is "".
3. `TestDirPrefersOrchDir`: `Dir(func(string) string { return "/x" })` is "/x".
4. `TestNoDaemonIsAnError`: an empty t.TempDir() with no socket and no port file: `Client` returns an error that names orchd.port.
Rewrite packages/orch-go/cmd/orch-status/main.go: keep `main()` and `run(args []string, getenv func(string) string, stdout io.Writer) int` (main passes `os.Getenv`). `run` parses `--timeout` as now, gets `dir` from `daemon.Dir(getenv)`, the client from `daemon.Client(dir, *timeout)`, then `response, err := client.DaemonStatusWithResponse(context.Background())`. When `response.JSON200 != nil`, print it as indented JSON (as now) and return 0. Otherwise decode `response.Body` into an `orchd.RPCError`: when that decodes with a non-empty Code, print `orch-status: <code>: <message>`; else print `orch-status: orchd answered <response.HTTPResponse.Status>`; return 1. Every other error prints `orch-status: <error>` and returns 1, as now. It imports only the standard library, internal/daemon and internal/orchd.
Rewrite packages/orch-go/cmd/orch-status/main_test.go: the fake orchd from dial_test.go's shape (unix socket in t.TempDir(), its own small helper in this file) answers `{"pid":42}` as application/json; `run(nil, func(string) string { return orchDir }, &stdout)` returns 0 and stdout contains `"pid": 42`. A second test: the handler answers status 404 with body `{"code":"UNKNOWN_AGENT","message":"no such agent"}`; run returns 1 and stdout is `orch-status: UNKNOWN_AGENT: no such agent\n`. Neither test checks the request's path or verb.
Delete packages/orch-go/internal/client/ and packages/orch-go/internal/protocol/ (every file in each), and packages/orch/protocol/rpc.schema.json.
Run `go -C packages/orch-go mod tidy`.
Verify: go -C packages/orch-go vet ./... and go -C packages/orch-go test ./internal/daemon/ ./cmd/orch-status/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
