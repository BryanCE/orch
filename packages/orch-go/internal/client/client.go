package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

// Client sends requests to the orchd that holds one orch dir.
type Client struct {
	http  *http.Client
	token string
	next  atomic.Int64
}

func endpoint(orchDir string) (network, address string, err error) {
	socket := filepath.Join(orchDir, protocol.DaemonFilesSocket)
	if _, err := os.Stat(socket); err == nil {
		return "unix", socket, nil
	} else if !os.IsNotExist(err) {
		return "", "", fmt.Errorf("stat %s: %w", socket, err)
	}

	portPath := filepath.Join(orchDir, protocol.DaemonFilesPort)
	portBytes, err := os.ReadFile(portPath)
	if err != nil {
		return "", "", fmt.Errorf("read %s: %w", portPath, err)
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(portBytes)))
	if err != nil || port < 1 || port > 65535 {
		return "", "", fmt.Errorf("invalid port in %s", portPath)
	}
	return "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), nil
}

func readToken(orchDir string) (string, error) {
	tokenPath := filepath.Join(orchDir, protocol.DaemonFilesToken)
	tokenBytes, err := os.ReadFile(tokenPath)
	if err == nil {
		return strings.TrimSpace(string(tokenBytes)), nil
	}
	if os.IsNotExist(err) {
		return "", nil
	}
	return "", fmt.Errorf("read %s: %w", tokenPath, err)
}

// New returns a client for the orchd that holds orchDir.
func New(orchDir string, timeout time.Duration) (*Client, error) {
	network, address, err := endpoint(orchDir)
	if err != nil {
		return nil, err
	}
	token, err := readToken(orchDir)
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}}
	return &Client{http: &http.Client{Transport: transport, Timeout: timeout}, token: token}, nil
}

// Do sends one request and reads its result as the method's. An error line comes back as *protocol.RPCError.
func Do[P, R any](ctx context.Context, c *Client, call protocol.Call[P, R], params P) (R, error) {
	var zero R
	id := c.next.Add(1)
	body, err := call.Request(id, params)
	if err != nil {
		return zero, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://orchd"+protocol.HTTPPathsRPC, bytes.NewReader(body))
	if err != nil {
		return zero, err
	}
	request.Header.Set("Content-Type", protocol.ContentTypesLines)
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return zero, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("orchd returned %s", response.Status)
	}

	reader := bufio.NewReader(response.Body)
	for {
		lineBytes, readErr := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(lineBytes)) > 0 {
			var line protocol.ServerLine
			if err := json.Unmarshal(lineBytes, &line); err != nil {
				return zero, fmt.Errorf("%s: orchd sent a line that is not a server line: %w", call.Method, err)
			}
			switch value := line.Value.(type) {
			case *protocol.ReplyLine:
				if value.ID != nil && *value.ID == id {
					return call.Result(value.Result)
				}
			case *protocol.ErrorLine:
				if value.ID != nil && *value.ID == id {
					return zero, &value.Error
				}
			}
		}
		if readErr != nil {
			if readErr != io.EOF {
				return zero, readErr
			}
			break
		}
	}
	return zero, fmt.Errorf("orchd closed the reply without an answer to %s", call.Method)
}
