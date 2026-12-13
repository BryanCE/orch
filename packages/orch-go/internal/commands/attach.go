package commands

// `orch attach <agent>`: this terminal becomes a viewer of the agent's live screen. The CLI
// talks only to this machine's orchd, which streams the screen from its own holder or carries
// it from the orchd of the host the agent runs on. Keystrokes and resizes go back the same way.
// The detach key, or closing the terminal, only stops viewing: the agent keeps running.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const clearScreen = "\x1b[H\x1b[2J\x1b[3J"
const pushTitle = "\x1b[22;0t"
const popTitle = "\x1b[23;0t"
const resetModes = "\x1b[?1049l\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1006l\x1b[?2004l\x1b[?25h\x1b[0m"
const attachID int64 = 1

// resizePollMs is how often the terminal's size is read while attached; a terminal reports a resize to no one else.
const resizePollMs = 200

// screenPiece is one screen chunk as the wire carries it.
type screenPiece struct {
	Kind   string `json:"kind"`
	Data   string `json:"data"`
	Reason string `json:"reason"`
}

func pieceOf(chunk orchd.ScreenChunk) (screenPiece, bool) {
	data, err := json.Marshal(chunk)
	if err != nil {
		return screenPiece{}, false
	}
	var piece screenPiece
	if json.Unmarshal(data, &piece) != nil {
		return screenPiece{}, false
	}
	return piece, true
}

// ScreenOutput is what one screen chunk writes to the viewer's terminal.
func ScreenOutput(chunk orchd.ScreenChunk) string {
	value, ok := pieceOf(chunk)
	if !ok {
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
	// Key is the key orchd streams the screen under.
	Key string
	// Open sends the request that opens the screen; it is the first on the connection.
	Open func(send ScreenSend, size ScreenSize)
	// Opened is called when orchd answers the open request.
	Opened func(result orchd.AttachScreenResult)
	// Replace clears the terminal before drawing a snapshot: the screen replaces what was there.
	Replace bool
	// Output, when set, is given every piece of output, as drawn.
	Output func(data string)
}

// ScreenSize is the terminal size sent when a screen opens or resizes.
type ScreenSize struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// DialScreen dials this machine's orchd for one viewing connection.
func DialScreen(ctx context.Context, services types.DaemonClient) (net.Conn, error) {
	if err := client.EnsureDaemon(ctx, os.Getenv, services.OrchDir, services.Logger, Stdout); err != nil {
		return nil, client.TranslateDaemonError(os.Getenv, services.OrchDir, err)
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	conn, err := client.ConnectDaemon(ctx, string(services.OrchDir), settings.Timeouts.DaemonProbeMS)
	if err != nil {
		return nil, client.TranslateDaemonError(os.Getenv, services.OrchDir, err)
	}
	return conn, nil
}

// CmdAttach attaches this terminal to an agent's live screen.
func CmdAttach(ctx context.Context, services types.DaemonClient, args []string) error {
	invocation, err := ParseCommand("attach", args)
	if err != nil {
		return err
	}
	if len(invocation.Positional) != 1 {
		return usageError(invocation)
	}
	if !IsTerminal(os.Stdin) || !IsTerminal(os.Stdout) {
		return Die("orch attach needs a terminal: run it in one")
	}
	return AttachTerminal(ctx, services, invocation.Positional[0])
}

// AttachTerminal resolves an agent and holds the terminal on its live screen.
func AttachTerminal(ctx context.Context, services types.DaemonClient, target string) error {
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	detach, err := cli.DetachByte(settings.Attach.DetachKey)
	if err != nil {
		return err
	}
	resolved, err := ResolveEntity(ctx, services, target, ResolveOptions{})
	if err != nil {
		return err
	}
	key := resolved.Entity.Key
	name := TargetName(resolved)
	conn, err := DialScreen(ctx, services)
	if err != nil {
		return err
	}
	// The host the agent runs on, once orchd has said; linked when it is not orchd's own.
	host, linked := "", false
	end, err := ViewScreen(ctx, services, conn, detach, ScreenView{
		Key:     key,
		Replace: true,
		Open: func(send ScreenSend, size ScreenSize) {
			send("attach-screen", map[string]any{"caller": identity.CallerCredential(os.Getenv), "key": key, "cols": size.Cols, "rows": size.Rows})
		},
		Opened: func(result orchd.AttachScreenResult) {
			host, linked = result.Host, result.Linked
			writeText(AttachTitle(name, host))
		},
	})
	if err != nil {
		return err
	}
	if end.Kind == "refused" {
		return Die(end.Message)
	}
	if end.Kind == "detached" {
		where := ""
		if linked {
			where = " on " + host
		}
		writeText(fmt.Sprintf("Detached from %s. It keeps running%s.\n", name, where))
	} else {
		writeText(fmt.Sprintf("%s: %s.\n", name, end.Reason))
	}
	return nil
}

// sttyOutput runs stty against this process's terminal and returns what it printed.
func sttyOutput(args ...string) (string, error) {
	command := exec.Command("stty", args...)
	command.Stdin = os.Stdin
	out, err := command.Output()
	return strings.TrimSpace(string(out)), err
}

// terminalSize is the terminal's size, or the size the pty settings name when it cannot be read.
func terminalSize(fallback ScreenSize) ScreenSize {
	text, err := sttyOutput("size")
	if err != nil {
		return fallback
	}
	fields := strings.Fields(text)
	if len(fields) != 2 {
		return fallback
	}
	rows, rowsErr := strconv.Atoi(fields[0])
	cols, colsErr := strconv.Atoi(fields[1])
	if rowsErr != nil || colsErr != nil {
		return fallback
	}
	return ScreenSize{Cols: cols, Rows: rows}
}

// decodeUTF8 returns the text of the bytes so far and the bytes of a character still arriving.
func decodeUTF8(pending, chunk []byte) (string, []byte) {
	data := append(append([]byte{}, pending...), chunk...)
	cut := len(data)
	for index := len(data) - 1; index >= 0 && index >= len(data)-utf8.UTFMax; index-- {
		if utf8.RuneStart(data[index]) {
			if !utf8.FullRune(data[index:]) {
				cut = index
			}
			break
		}
	}
	return string(data[:cut]), data[cut:]
}

// ViewScreen holds the terminal on one screen orchd streams until the viewer detaches or the screen ends.
func ViewScreen(ctx context.Context, services types.DaemonClient, conn net.Conn, detach byte, screen ScreenView) (ScreenEnd, error) {
	if strings.TrimSpace(screen.Key) == "" {
		return ScreenEnd{}, errors.New("empty screen key")
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return ScreenEnd{}, err
	}
	fallback := ScreenSize{Cols: int(settings.Pty.Cols), Rows: int(settings.Pty.Rows)}
	saved, err := sttyOutput("-g")
	if err != nil {
		return ScreenEnd{}, fmt.Errorf("orch attach needs a terminal: %w", err)
	}
	key := screen.Key
	var (
		mutex    sync.Mutex
		nextID   = attachID
		closed   bool
		finished bool
	)
	done := make(chan ScreenEnd, 1)
	stop := make(chan struct{})
	send := func(method string, params any) {
		encodedParams, err := json.Marshal(params)
		if err != nil {
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		if closed {
			return
		}
		id := nextID
		nextID++
		_, _ = io.WriteString(conn, wire.EncodeRequest(id, method, encodedParams, nil))
	}
	finish := func(end ScreenEnd) {
		mutex.Lock()
		if finished {
			mutex.Unlock()
			return
		}
		finished = true
		closed = true
		mutex.Unlock()
		close(stop)
		_, _ = sttyOutput(saved)
		writeText(resetModes + popTitle + "\r\n")
		_ = conn.Close()
		done <- end
	}
	onScreen := func(chunk orchd.ScreenChunk) {
		piece, ok := pieceOf(chunk)
		if !ok {
			return
		}
		if piece.Kind == "end" {
			finish(ScreenEnd{Kind: "ended", Reason: piece.Reason})
			return
		}
		if screen.Output != nil {
			screen.Output(piece.Data)
		}
		if screen.Replace {
			writeText(ScreenOutput(chunk))
		} else {
			writeText(piece.Data)
		}
	}
	onLine := func(line any) {
		switch held := line.(type) {
		case orchd.ReplyLine:
			if held.Id != nil && *held.Id == attachID {
				encoded, err := json.Marshal(held.Result)
				if err != nil {
					finish(ScreenEnd{Kind: "refused", Message: err.Error()})
					return
				}
				decoded, err := wire.DaemonResult("attach-screen", encoded, wire.Protocol())
				if err != nil {
					finish(ScreenEnd{Kind: "refused", Message: err.Error()})
					return
				}
				var result orchd.AttachScreenResult
				if err := json.Unmarshal(decoded, &result); err != nil {
					finish(ScreenEnd{Kind: "refused", Message: err.Error()})
					return
				}
				if screen.Opened != nil {
					screen.Opened(result)
				}
			}
		case orchd.ErrorLine:
			if held.Id != nil && *held.Id == attachID {
				finish(ScreenEnd{Kind: "refused", Message: held.Error.Message})
			} else {
				services.Logger.Debug("attach.request-refused", LogFields(map[string]any{"key": key, "error": held.Error.Message}), nil)
			}
		case orchd.ScreenLine:
			if held.Key == key {
				onScreen(held.Chunk)
			}
		}
	}

	go func() {
		reader := bufio.NewReader(conn)
		for {
			raw, err := reader.ReadString('\n')
			if err != nil {
				if errors.Is(err, io.EOF) {
					finish(ScreenEnd{Kind: "ended", Reason: "orchd closed the connection"})
				} else {
					finish(ScreenEnd{Kind: "ended", Reason: "the connection to orchd failed: " + err.Error()})
				}
				return
			}
			if line := wire.DecodeLine(strings.TrimSuffix(raw, "\n")); line != nil {
				onLine(line)
			}
		}
	}()

	writeText(pushTitle)
	if _, err := sttyOutput("raw", "-echo"); err != nil {
		finish(ScreenEnd{Kind: "ended", Reason: "the terminal could not be put in raw mode: " + err.Error()})
		return <-done, nil
	}
	go func() {
		var pending []byte
		buffer := make([]byte, 4096)
		for {
			count, err := os.Stdin.Read(buffer)
			if count > 0 {
				select {
				case <-stop:
					return
				default:
				}
				forward, detached := cli.SplitAtDetach(buffer[:count], detach)
				var data string
				data, pending = decodeUTF8(pending, forward)
				if len(data) > 0 {
					send("screen-input", map[string]any{"key": key, "data": data})
				}
				if detached {
					finish(ScreenEnd{Kind: "detached"})
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	size := terminalSize(fallback)
	go func() {
		last := size
		ticker := time.NewTicker(resizePollMs * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				current := terminalSize(last)
				if current != last {
					last = current
					send("screen-resize", map[string]any{"key": key, "cols": current.Cols, "rows": current.Rows})
				}
			}
		}
	}()
	screen.Open(send, size)
	select {
	case end := <-done:
		return end, nil
	case <-ctx.Done():
		finish(ScreenEnd{Kind: "ended", Reason: "attach was cancelled"})
		return <-done, nil
	}
}
