package client_test

import (
	"bufio"
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"io"
	"net"
	"os"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestServeHostLinkHandshakeAndPipe(t *testing.T) {
	orchDir := types.OrchDir(t.TempDir())
	paths := client.DaemonRuntimeFiles(orchDir)
	if err := os.WriteFile(paths.Token, []byte("peer-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	local, remote := net.Pipe()
	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	var output bytesBuffer
	serverErr := make(chan error, 1)
	go func() {
		line, err := bufio.NewReader(remote).ReadString('\n')
		if err != nil {
			serverErr <- err
			return
		}
		var request struct {
			ID     int64  `json:"id"`
			Method string `json:"method"`
			Params struct {
				Origin string `json:"origin"`
				Token  string `json:"token"`
			} `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &request); err != nil {
			serverErr <- err
			return
		}
		if request.ID != 0 || request.Method != "peer-hello" || request.Params.Origin != "host-origin" || request.Params.Token != "peer-token" {
			serverErr <- io.ErrUnexpectedEOF
			return
		}
		if _, err := io.WriteString(remote, "orchd-to-link"); err != nil {
			serverErr <- err
			return
		}
		serverErr <- remote.Close()
	}()
	options := client.ServeOptions{OrchDir: orchDir, Origin: orchd.HostId("host-origin"), Getenv: func(string) string { return "" }}
	client.SetDial(&options, func(context.Context) (net.Conn, error) { return local, nil })
	if err := client.ServeHostLink(context.Background(), reader, &output, options); err != nil {
		t.Fatal(err)
	}
	if err := <-serverErr; err != nil {
		t.Fatal(err)
	}
	if output.String() != "orchd-to-link" {
		t.Fatalf("output %q", output.String())
	}
}

type bytesBuffer struct{ value []byte }

func (b *bytesBuffer) Write(data []byte) (int, error) {
	b.value = append(b.value, data...)
	return len(data), nil
}
func (b *bytesBuffer) String() string { return string(b.value) }

func TestServeHostLinkReadFailure(t *testing.T) {
	orchDir := types.OrchDir(t.TempDir())
	local, remote := net.Pipe()
	t.Cleanup(func() { _ = remote.Close() })
	options := client.ServeOptions{OrchDir: orchDir, Getenv: func(string) string { return "" }}
	client.SetDial(&options, func(context.Context) (net.Conn, error) { return local, nil })
	if err := client.ServeHostLink(context.Background(), strings.NewReader(""), io.Discard, options); err == nil {
		t.Fatal("expected missing token error")
	}

}
