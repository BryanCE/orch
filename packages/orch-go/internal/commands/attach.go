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
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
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
func DialScreen(ctx context.Context, services types.DaemonClient) (net.Conn, error) {
	if err := client.EnsureDaemon(ctx, services.Settings, os.Getenv, services.OrchDir, services.Logger, Stdout); err != nil {
		return nil, client.TranslateDaemonError(services.Settings, os.Getenv, services.OrchDir, err)
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	conn, err := client.ConnectDaemon(ctx, string(services.OrchDir), settings.Timeouts.DaemonProbeMS)
	if err != nil {
		return nil, client.TranslateDaemonError(services.Settings, os.Getenv, services.OrchDir, err)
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
		return refusal.Die("orch attach needs a terminal: run it in one")
	}
	return attachTerminal(ctx, services, invocation.Positional[0])
}

// attachTerminal resolves an agent and holds the terminal on its live screen.
func attachTerminal(ctx context.Context, services types.DaemonClient, target string) error {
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
			SendCall(send, wire.AttachScreenCall(wire.AttachScreenParams{Caller: identity.CallerCredential(os.Getenv), Key: key, Cols: int64(size.Cols), Rows: int64(size.Rows)}))
		},
		Opened: func(result orchd.AttachScreenResult) {
			host, linked = result.Host, result.Linked
			Print(AttachTitle(name, host))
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
		Print(fmt.Sprintf("Detached from %s. It keeps running%s.\n", name, where))
	} else {
		Print(fmt.Sprintf("%s: %s.\n", name, end.Reason))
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
func ViewScreen(ctx context.Context, services types.DaemonClient, conn net.Conn, detach byte, screen ScreenView) (screenEnd, error) {
	if strings.TrimSpace(screen.Key) == "" {
		return screenEnd{}, errors.New("empty screen key")
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return screenEnd{}, err
	}
	fallback := ScreenSize{Cols: int(settings.Pty.Cols), Rows: int(settings.Pty.Rows)}
	restoreTerminal := func() error { return nil }
	key := screen.Key
	var (
		mutex    sync.Mutex
		nextID   = attachID
		closed   bool
		finished bool
	)
	done := make(chan screenEnd, 1)
	stop := make(chan struct{})
	var finish func(end screenEnd)
	send := func(request screenRequest) {
		mutex.Lock()
		if closed {
			mutex.Unlock()
			return
		}
		id := nextID
		nextID++
		_, err := io.WriteString(conn, wire.EncodeRequest(id, request.method, request.params, orchd.Optional[string]{}))
		mutex.Unlock()
		if err != nil {
			finish(screenEnd{Kind: "ended", Reason: "the connection to orchd failed: " + err.Error()})
		}
	}
	finish = func(end screenEnd) {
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
		if err := restoreNow(); err != nil {
			end.Message = strings.TrimPrefix(end.Message+"; restoring the terminal failed: "+err.Error(), "; ")
		}
		Print(resetModes + popTitle + "\r\n")
		if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			end.Message = strings.TrimPrefix(end.Message+"; closing the connection to orchd failed: "+err.Error(), "; ")
		}
		done <- end
	}
	onScreen := func(chunk orchd.ScreenChunk) {
		piece, ok := pieceOf(chunk)
		if !ok {
			return
		}
		if piece.Kind == "end" {
			finish(screenEnd{Kind: "ended", Reason: piece.Reason})
			return
		}
		if screen.Output != nil {
			screen.Output(piece.Data)
		}
		if screen.Replace {
			Print(ScreenOutput(chunk))
		} else {
			Print(piece.Data)
		}
	}
	onLine := func(line wire.Line) {
		switch held := line.(type) {
		case wire.ReplyLine:
			if held.Id.Set && held.Id.Value == attachID {
				result, err := wire.DecodeResult[orchd.AttachScreenResult]("attach-screen", held.Result)
				if err != nil {
					finish(screenEnd{Kind: "refused", Message: err.Error()})
					return
				}
				if screen.Opened != nil {
					screen.Opened(result)
				}
			}
		case wire.ErrorLine:
			if held.Id.Set && held.Id.Value == attachID {
				finish(screenEnd{Kind: "refused", Message: held.Error.Message})
			} else {
				services.Logger.Debug("attach.request-refused", orchlog.Text("key", key), orchlog.Text("error", held.Error.Message))
			}
		case wire.ScreenLine:
			if held.Key == key {
				onScreen(held.Chunk)
			}
		case wire.DeliveryLine, wire.EventLine, wire.MonitorLine, wire.SnapshotRequiredLine:
			services.Logger.Error("attach.unexpected-line", orchlog.Text("key", key), orchlog.Text("type", fmt.Sprintf("%T", line)))
		}
	}

	go func() {
		reader := bufio.NewReader(conn)
		for {
			raw, err := reader.ReadString('\n')
			if err != nil {
				if errors.Is(err, io.EOF) {
					finish(screenEnd{Kind: "ended", Reason: "orchd closed the connection"})
				} else {
					finish(screenEnd{Kind: "ended", Reason: "the connection to orchd failed: " + err.Error()})
				}
				return
			}
			if line := wire.DecodeLine(strings.TrimSuffix(raw, "\n")); line != nil {
				onLine(line)
			}
		}
	}()

	Print(pushTitle)
	restore, err := tui.SetRawMode(os.Stdin)
	if err != nil {
		finish(screenEnd{Kind: "ended", Reason: "the terminal could not be put in raw mode: " + err.Error()})
		return <-done, nil
	}
	mutex.Lock()
	if finished {
		mutex.Unlock()
		return <-done, restore()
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
					SendCall(send, wire.ScreenInputCall(wire.ScreenInputParams{Key: key, Data: data}))
				}
				if detached {
					finish(screenEnd{Kind: "detached"})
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
			SendCall(send, wire.ScreenResizeCall(wire.ScreenResizeParams{Key: key, Cols: int64(current.Cols), Rows: int64(current.Rows)}))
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
		finish(screenEnd{Kind: "ended", Reason: "attach was cancelled"})
		return <-done, nil
	}
}
