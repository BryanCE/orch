package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ServeOptions configures the far end of a host link.
type ServeOptions struct {
	OrchDir          types.OrchDir
	Timeouts         TimeoutsSource
	Origin           orchd.HostId
	Logger           types.Logger
	ConnectTimeoutMs int64
	Now              func() time.Time
	Getenv           func(string) string
	Environ          func() []string
	Start            func(context.Context, string, ...string) *exec.Cmd
	dial             func(context.Context) (net.Conn, error)
}

func dialOrchd(ctx context.Context, options ServeOptions) (net.Conn, error) {
	if err := EnsureDaemon(ctx, options.Now, options.Timeouts, options.Getenv, options.Environ, options.Start, options.OrchDir, options.Logger, io.Discard); err != nil {
		return nil, err
	}
	return ConnectDaemon(ctx, string(options.OrchDir), options.ConnectTimeoutMs)
}

// ServeHostLink pipes one link to this host's orchd until either side ends.
func ServeHostLink(ctx context.Context, input io.Reader, output io.Writer, options ServeOptions) (err error) {
	var conn net.Conn
	if options.dial != nil {
		conn, err = options.dial(ctx)
	} else {
		conn, err = dialOrchd(ctx, options)
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	home, _ := os.UserHomeDir()
	paths := EndpointPaths(ctx, options.Getenv, runtime.GOOS, os.TempDir(), home, options.OrchDir)
	tokenData, err := os.ReadFile(paths.Token)
	if err != nil {
		return err
	}
	params, err := json.Marshal(orchd.PeerHelloRequest{Origin: options.Origin, Token: js.Trim(string(tokenData))})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(conn, wire.EncodeRequest(0, "peer-hello", params, orchd.Optional[string]{})); err != nil {
		return err
	}

	finished := make(chan error, 2)
	go func() { _, copyErr := io.Copy(conn, input); finished <- copyErr }()
	go func() { _, copyErr := io.Copy(output, conn); finished <- copyErr }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case copyErr := <-finished:
		return copyErr
	}
}
