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
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const clearScreen = "\x1b[H\x1b[2J\x1b[3J"
const pushTitle = "\x1b[22;0t"
const popTitle = "\x1b[23;0t"
const resetModes = "\x1b[?1049l\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1006l\x1b[?2004l\x1b[?25h\x1b[0m"
const attachID int64 = 1

// screenPiece is one screen chunk: a snapshot or output carries Data, the end of the stream carries Reason.
type screenPiece struct {
	Kind   string
	Data   string
	Reason string
}

// pieceOf reads one screen chunk as the piece the viewer writes. A chunk it cannot read gives false.
func pieceOf(chunk orchd.ScreenChunk) (screenPiece, bool) {
	kind, err := chunk.Kind()
	if err != nil {
		return screenPiece{}, false
	}
	switch kind {
	case orchd.ScreenChunkKindSnapshot:
		snapshot, err := chunk.AsSnapshot()
		if err != nil {
			return screenPiece{}, false
		}
		return screenPiece{Kind: string(kind), Data: snapshot.Data}, true
	case orchd.ScreenChunkKindData:
		data, err := chunk.AsData()
		if err != nil {
			return screenPiece{}, false
		}
		return screenPiece{Kind: string(kind), Data: data.Data}, true
	case orchd.ScreenChunkKindEnd:
		end, err := chunk.AsEnd()
		if err != nil {
			return screenPiece{}, false
		}
		return screenPiece{Kind: string(kind), Reason: end.Reason}, true
	default:
		return screenPiece{}, false
	}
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

// ScreenParams are the params of the requests a viewing connection sends.
type ScreenParams interface {
	wire.AttachScreenParams | wire.HostAuthorizeParams | wire.ScreenInputParams | wire.ScreenResizeParams
}

// ScreenRequest is one request on the viewing connection: a method and its params.
type ScreenRequest struct {
	method string
	params any
}

// NewScreenRequest is the request that calls method with params.
func NewScreenRequest[P ScreenParams](method string, params P) ScreenRequest {
	return ScreenRequest{method: method, params: params}
}

// ScreenSend sends one request on the viewing connection.
type ScreenSend func(request ScreenRequest)

// CallerParam is the caller credential of this process, as orchd's requests carry it.
func CallerParam() orchd.Caller {
	return identity.CallerCredential(os.Getenv).Caller()
}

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
	if !util.IsTerminal(os.Stdin) || !util.IsTerminal(os.Stdout) {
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
			send(NewScreenRequest("attach-screen", wire.AttachScreenParams{Caller: CallerParam(), Key: key, Cols: int64(size.Cols), Rows: int64(size.Rows)}))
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

// terminalSize is the terminal's size, or the size the pty settings name when it cannot be read.
func terminalSize(fallback ScreenSize) ScreenSize {
	cols, rows, err := tui.TerminalSize(os.Stdout)
	if err != nil || cols <= 0 || rows <= 0 {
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
	restoreTerminal := func() {}
	key := screen.Key
	var (
		mutex    sync.Mutex
		nextID   = attachID
		closed   bool
		finished bool
	)
	done := make(chan ScreenEnd, 1)
	stop := make(chan struct{})
	send := func(request ScreenRequest) {
		encodedParams, err := json.Marshal(request.params)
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
		_, _ = io.WriteString(conn, wire.EncodeRequest(id, request.method, encodedParams, nil))
	}
	finish := func(end ScreenEnd) {
		mutex.Lock()
		if finished {
			mutex.Unlock()
			return
		}
		finished = true
		closed = true
		restoreNow := restoreTerminal
		mutex.Unlock()
		close(stop)
		restoreNow()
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
	onLine := func(line wire.Line) {
		switch held := line.(type) {
		case wire.ReplyLine:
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
		case wire.ErrorLine:
			if held.Id != nil && *held.Id == attachID {
				finish(ScreenEnd{Kind: "refused", Message: held.Error.Message})
			} else {
				services.Logger.Debug("attach.request-refused", orchlog.Fields(map[string]any{"key": key, "error": held.Error.Message}), nil)
			}
		case wire.ScreenLine:
			if held.Key == key {
				onScreen(held.Chunk)
			}
		default:
			services.Logger.Error("attach.unexpected-line", orchlog.Fields(map[string]any{"key": key, "type": fmt.Sprintf("%T", line)}), nil)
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
	restore, err := tui.SetRawMode(os.Stdin)
	if err != nil {
		finish(ScreenEnd{Kind: "ended", Reason: "the terminal could not be put in raw mode: " + err.Error()})
		return <-done, nil
	}
	mutex.Lock()
	if finished {
		mutex.Unlock()
		restore()
		return <-done, nil
	}
	restoreTerminal = restore
	mutex.Unlock()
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
					send(NewScreenRequest("screen-input", wire.ScreenInputParams{Key: key, Data: data}))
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
	last := size
	var resizeMutex sync.Mutex
	stopResize := tui.OnResize(func() {
		resizeMutex.Lock()
		defer resizeMutex.Unlock()
		current := terminalSize(last)
		if current != last {
			last = current
			send(NewScreenRequest("screen-resize", wire.ScreenResizeParams{Key: key, Cols: int64(current.Cols), Rows: int64(current.Rows)}))
		}
	})
	go func() {
		<-stop
		stopResize()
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
