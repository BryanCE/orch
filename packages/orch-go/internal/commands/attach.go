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
	"strings"
	"sync"
	"unicode/utf8"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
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

// screenPiece is one screen chunk: a snapshot or output carries data, the end of the stream carries reason.
type screenPiece struct {
	kind   string
	data   string
	reason string
}

// pieceOf reads one screen chunk as the piece the viewer writes. A chunk it cannot read gives false.
func pieceOf(chunk orchd.ScreenChunk) (screenPiece, bool) {
	variant, err := chunk.Variant()
	if err != nil {
		return screenPiece{}, false
	}
	switch piece := variant.(type) {
	case orchd.ScreenChunkSnapshot:
		return screenPiece{kind: string(orchd.ScreenChunkKindSnapshot), data: piece.Data}, true
	case orchd.ScreenChunkData:
		return screenPiece{kind: string(orchd.ScreenChunkKindData), data: piece.Data}, true
	case orchd.ScreenChunkEnd:
		return screenPiece{kind: string(orchd.ScreenChunkKindEnd), reason: piece.Reason}, true
	}
	return screenPiece{}, false
}

// screenOutput is what one screen chunk writes to the viewer's terminal.
func screenOutput(chunk orchd.ScreenChunk) string {
	value, ok := pieceOf(chunk)
	if !ok {
		return ""
	}
	if value.kind == "snapshot" {
		return clearScreen + value.data
	}
	return value.data
}

// attachTitle is the terminal title while attached.
func attachTitle(name, host string) string { return "\x1b]0;" + name + " on " + host + "\x07" }

// screenEnd describes how a viewing session ended.
type screenEnd struct {
	Kind    string `json:"kind"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// screenRequest is one request on the viewing connection: a method and its params as JSON.
type screenRequest struct {
	method string
	params json.RawMessage
}

// ScreenSend sends one request on the viewing connection.
type ScreenSend func(request screenRequest)

// SendCall sends call on the viewing connection. A call whose params will not encode is not sent.
func SendCall[R any](send ScreenSend, call wire.Call[R]) {
	params, err := wire.CallParams(call)
	if err != nil {
		return
	}
	send(screenRequest{method: call.Method(), params: params})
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
func DialScreen(ctx context.Context, out *output.Output, services types.DaemonClient) (net.Conn, error) {
	if err := client.EnsureDaemon(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, out); err != nil {
		return nil, client.TranslateDaemonError(ctx, services.Settings, services.Getenv, services.OrchDir, err)
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	conn, err := client.ConnectDaemon(ctx, string(services.OrchDir), settings.Timeouts.DaemonProbeMS)
	if err != nil {
		return nil, client.TranslateDaemonError(ctx, services.Settings, services.Getenv, services.OrchDir, err)
	}
	return conn, nil
}

// CmdAttach attaches this terminal to an agent's live screen.
func CmdAttach(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	invocation, err := ParseCommand("attach", args)
	if err != nil {
		return err
	}
	if len(invocation.Positional) != 1 {
		return usageError(invocation)
	}
	if !util.IsTerminal(os.Stdin) || !util.IsTerminal(os.Stdout) {
		return refusal.Die("orch attach needs a terminal: run it in one")
	}
	return attachTerminal(ctx, out, services, invocation.Positional[0])
}

// attachTerminal resolves an agent and holds the terminal on its live screen.
func attachTerminal(ctx context.Context, out *output.Output, services types.DaemonClient, target string) error {
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	detach, err := cli.DetachByte(settings.Attach.DetachKey)
	if err != nil {
		return err
	}
	resolved, err := ResolveEntity(ctx, out, services, target, ResolveOptions{})
	if err != nil {
		return err
	}
	key := resolved.Entity.Key
	name := TargetName(resolved)
	conn, err := DialScreen(ctx, out, services)
	if err != nil {
		return err
	}
	// The host the agent runs on, once orchd has said; linked when it is not orchd's own.
	host, linked := "", false
	end, err := ViewScreen(ctx, out, services, conn, detach, ScreenView{
		Key:     key,
		Replace: true,
		Open: func(send ScreenSend, size ScreenSize) {
			SendCall(send, wire.AttachScreenCall(wire.AttachScreenParams{Caller: identity.CallerCredential(services.Getenv), Key: key, Cols: int64(size.Cols), Rows: int64(size.Rows)}))
		},
		Opened: func(result orchd.AttachScreenResult) {
			host, linked = result.Host, result.Linked
			out.Print(attachTitle(name, host))
		},
	})
	if err != nil {
		return err
	}
	if end.Kind == "refused" {
		return refusal.Die(end.Message)
	}
	if end.Kind == "detached" {
		where := ""
		if linked {
			where = " on " + host
		}
		out.Print(fmt.Sprintf("Detached from %s. It keeps running%s.\n", name, where))
	} else {
		out.Print(fmt.Sprintf("%s: %s.\n", name, end.Reason))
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
func ViewScreen(ctx context.Context, out *output.Output, services types.DaemonClient, conn net.Conn, detach byte, screen ScreenView) (screenEnd, error) {
	if strings.TrimSpace(screen.Key) == "" {
		return screenEnd{}, errors.New("empty screen key")
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return screenEnd{}, err
	}
	fallback := ScreenSize{Cols: int(settings.Pty.Cols), Rows: int(settings.Pty.Rows)}
	v := &screenViewer{
		logger: services.Logger, conn: conn, screen: screen, out: out, nextID: attachID,
		restoreTerminal: func() error { return nil }, done: make(chan screenEnd, 1), stop: make(chan struct{}),
	}
	go v.readLines()

	out.Print(pushTitle)
	restore, err := tui.SetRawMode(os.Stdin)
	if err != nil {
		v.finish(screenEnd{Kind: "ended", Reason: "the terminal could not be put in raw mode: " + err.Error()})
		return <-v.done, nil
	}
	if !v.holdRestore(restore) {
		return <-v.done, restore()
	}
	go v.forwardInput(detach)
	size := terminalSize(fallback)
	v.followResize(size)
	screen.Open(v.send, size)
	select {
	case end := <-v.done:
		return end, nil
	case <-ctx.Done():
		v.finish(screenEnd{Kind: "ended", Reason: "attach was cancelled"})
		return <-v.done, nil
	}
}

// screenViewer is one terminal viewing one screen over a connection to orchd.
type screenViewer struct {
	logger types.Logger
	conn   net.Conn
	screen ScreenView
	out    *output.Output
	done   chan screenEnd
	stop   chan struct{}

	mutex           sync.Mutex
	nextID          int64
	closed          bool
	finished        bool
	restoreTerminal func() error
}

// send writes one request on the connection, and ends the view when the write fails.
func (v *screenViewer) send(request screenRequest) {
	v.mutex.Lock()
	if v.closed {
		v.mutex.Unlock()
		return
	}
	id := v.nextID
	v.nextID++
	_, err := io.WriteString(v.conn, wire.EncodeRequest(id, request.method, request.params, orchd.Optional[string]{}))
	v.mutex.Unlock()
	if err != nil {
		v.finish(screenEnd{Kind: "ended", Reason: "the connection to orchd failed: " + err.Error()})
	}
}

// finish ends the view once: it restores the terminal, closes the connection and reports how it ended.
func (v *screenViewer) finish(end screenEnd) {
	v.mutex.Lock()
	if v.finished {
		v.mutex.Unlock()
		return
	}
	v.finished = true
	v.closed = true
	restoreNow := v.restoreTerminal
	v.mutex.Unlock()
	close(v.stop)
	if err := restoreNow(); err != nil {
		end.Message = strings.TrimPrefix(end.Message+"; restoring the terminal failed: "+err.Error(), "; ")
	}
	v.out.Print(resetModes + popTitle + "\r\n")
	if err := v.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		end.Message = strings.TrimPrefix(end.Message+"; closing the connection to orchd failed: "+err.Error(), "; ")
	}
	v.done <- end
}

// holdRestore keeps the terminal's restore for finish, and reports false when the view already ended.
func (v *screenViewer) holdRestore(restore func() error) bool {
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.finished {
		return false
	}
	v.restoreTerminal = restore
	return true
}

// onScreen draws one chunk of the screen, or ends the view on its end.
func (v *screenViewer) onScreen(chunk orchd.ScreenChunk) {
	piece, ok := pieceOf(chunk)
	if !ok {
		return
	}
	if piece.kind == "end" {
		v.finish(screenEnd{Kind: "ended", Reason: piece.reason})
		return
	}
	if v.screen.Output != nil {
		v.screen.Output(piece.data)
	}
	if v.screen.Replace {
		v.out.Print(screenOutput(chunk))
	} else {
		v.out.Print(piece.data)
	}
}

// onLine takes one line orchd sent: the answer to the open, a refusal, or a chunk of the screen.
func (v *screenViewer) onLine(line wire.Line) {
	key := v.screen.Key
	switch held := line.(type) {
	case wire.ReplyLine:
		if held.Id.Set && held.Id.Value == attachID {
			v.onOpened(held)
		}
	case wire.ErrorLine:
		if held.Id.Set && held.Id.Value == attachID {
			v.finish(screenEnd{Kind: "refused", Message: held.Error.Message})
		} else {
			v.logger.Debug("attach.request-refused", orchlog.Text("key", key), orchlog.Text("error", held.Error.Message))
		}
	case wire.ScreenLine:
		if held.Key == key {
			v.onScreen(held.Chunk)
		}
	case wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.SnapshotRequiredLine:
		v.logger.Error("attach.unexpected-line", orchlog.Text("key", key), orchlog.Text("type", fmt.Sprintf("%T", line)))
	}
}

// onOpened hands orchd's answer to the open to the screen, or ends the view when it does not decode.
func (v *screenViewer) onOpened(reply wire.ReplyLine) {
	result, err := wire.DecodeResult[orchd.AttachScreenResult]("attach-screen", reply.Result)
	if err != nil {
		v.finish(screenEnd{Kind: "refused", Message: err.Error()})
		return
	}
	if v.screen.Opened != nil {
		v.screen.Opened(result)
	}
}

// readLines reads orchd's lines until the connection ends.
func (v *screenViewer) readLines() {
	reader := bufio.NewReader(v.conn)
	for {
		raw, err := reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			v.finish(screenEnd{Kind: "ended", Reason: "orchd closed the connection"})
			return
		}
		if err != nil {
			v.finish(screenEnd{Kind: "ended", Reason: "the connection to orchd failed: " + err.Error()})
			return
		}
		if line := wire.DecodeLine(strings.TrimSuffix(raw, "\n")); line != nil {
			v.onLine(line)
		}
	}
}

// forwardInput sends what the viewer types to the screen until the detach key or the view's end.
func (v *screenViewer) forwardInput(detach byte) {
	var pending []byte
	buffer := make([]byte, 4096)
	for {
		count, err := os.Stdin.Read(buffer)
		if count > 0 {
			select {
			case <-v.stop:
				return
			default:
			}
			forward, detached := cli.SplitAtDetach(buffer[:count], detach)
			var data string
			data, pending = decodeUTF8(pending, forward)
			if len(data) > 0 {
				SendCall(v.send, wire.ScreenInputCall(wire.ScreenInputParams{Key: v.screen.Key, Data: data}))
			}
			if detached {
				v.finish(screenEnd{Kind: "detached"})
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// followResize sends the terminal's new size to the screen on each resize, until the view ends.
func (v *screenViewer) followResize(size ScreenSize) {
	last := size
	var resizeMutex sync.Mutex
	stopResize := tui.OnResize(func() {
		resizeMutex.Lock()
		defer resizeMutex.Unlock()
		current := terminalSize(last)
		if current != last {
			last = current
			SendCall(v.send, wire.ScreenResizeCall(wire.ScreenResizeParams{Key: v.screen.Key, Cols: int64(current.Cols), Rows: int64(current.Rows)}))
		}
	})
	go func() {
		<-v.stop
		stopResize()
	}()
}
