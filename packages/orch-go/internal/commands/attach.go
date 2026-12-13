package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const clearScreen = "\x1b[H\x1b[2J\x1b[3J"
const pushTitle = "\x1b[22;0t"
const popTitle = "\x1b[23;0t"
const resetModes = "\x1b[?1049l\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1006l\x1b[?2004l\x1b[?25h\x1b[0m"
const attachID int64 = 1

// ScreenOutput is what one screen chunk writes to the viewer's terminal.
func ScreenOutput(chunk orchd.ScreenChunk) string {
	data, err := json.Marshal(chunk)
	if err != nil {
		return ""
	}
	var value struct {
		Kind string `json:"kind"`
		Data string `json:"data"`
	}
	if json.Unmarshal(data, &value) != nil {
		return ""
	}
	if value.Kind == "snapshot" {
		return clearScreen + value.Data
	}
	return value.Data
}

// AttachTitle is the terminal title while attached.
func AttachTitle(name, host string) string { return "\x1b]0;" + name + " on " + host + "\x07" }

// ScreenEnd describes how a viewing session ended.
type ScreenEnd struct {
	Kind    string `json:"kind"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// ScreenSend sends one request on the viewing connection.
type ScreenSend func(method string, params any)

// ScreenView describes one screen orchd streams to this terminal.
type ScreenView struct {
	Key     string
	Open    func(send ScreenSend, size ScreenSize)
	Opened  func(result orchd.AttachScreenResult)
	Replace bool
	Output  func(data string)
}

// ScreenSize is the terminal size sent when a screen opens or resizes.
type ScreenSize struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// DialScreen dials this machine's orchd for one viewing connection.
func DialScreen(ctx context.Context, services types.DaemonClient) (net.Conn, error) {
	if err := EnsureDaemon(ctx, services.OrchDir, services.Logger); err != nil {
		return nil, TranslateDaemonError(services.OrchDir, err)
	}
	return ConnectDaemon(ctx, services.OrchDir, services.Settings.Current().Timeouts.DaemonProbeMs)
}

// CmdAttach attaches this terminal to an agent's live screen.
func CmdAttach(ctx context.Context, services types.DaemonClient, args []string) error {
	invocation, err := ParseCommand("attach", args)
	if err != nil {
		return err
	}
	if len(invocation.Positional) != 1 {
		return UsageError(invocation)
	}
	return AttachTerminal(ctx, services, invocation.Positional[0])
}

// AttachTerminal resolves an agent and holds the terminal on its live screen.
func AttachTerminal(ctx context.Context, services types.DaemonClient, target string) error {
	resolved, err := ResolveEntity(ctx, services, target)
	if err != nil {
		return err
	}
	name := TargetName(resolved)
	conn, err := DialScreen(ctx, services)
	if err != nil {
		return err
	}
	defer conn.Close()
	return ViewScreen(ctx, services, conn, resolved.Entity.Key, name)
}

// ViewScreen holds the terminal on one screen orchd streams until the viewer detaches or the screen ends.
func ViewScreen(ctx context.Context, services types.DaemonClient, conn net.Conn, key, name string) error {
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("empty screen key")
	}
	return StreamScreen(ctx, services, conn, key, name, attachID, clearScreen, pushTitle, popTitle, resetModes)
}
