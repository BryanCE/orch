package client_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type serveOutput struct {
	output   strings.Builder
	received chan struct{}
}

func (w *serveOutput) Write(p []byte) (int, error) {
	n, err := w.output.Write(p)
	if n > 0 {
		select {
		case w.received <- struct{}{}:
		default:
		}
	}
	return n, err
}

func TestServeHostLinkParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/daemon/client/serve.ts") {
		t.Run(call.Fn, func(t *testing.T) {
			dir := clienttest.Dir(t)
			orchDir := types.OrchDir(dir)
			paths := client.DaemonRuntimeFiles(orchDir)
			if err := os.WriteFile(paths.Token, []byte("peer-token\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			fake := clienttest.Serve(t, dir, clienttest.ModeAccept, "unix")
			reader, writer := io.Pipe()
			output := &serveOutput{received: make(chan struct{}, 1)}
			options := client.ServeOptions{
				OrchDir: orchDir,
				Origin:  orchd.HostId("host-origin"),
			}
			client.SetDial(&options, func(context.Context) (net.Conn, error) { return net.Dial("unix", filepath.Join(dir, "orchd.sock")) })
			serveErr := make(chan error, 1)
			go func() { serveErr <- client.ServeHostLink(context.Background(), reader, output, options) }()
			<-output.received
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := <-serveErr; err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, map[string]any{"output": output.output.String(), "sent": fake.Sent()})
		})
	}
}
