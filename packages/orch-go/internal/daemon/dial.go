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
