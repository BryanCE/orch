package server_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

type testScreenOutput struct {
	lines     []string
	blockNext bool
	drain     func()
}

func (o *testScreenOutput) Write(data string) bool {
	o.lines = append(o.lines, data)
	accepted := !o.blockNext
	o.blockNext = false
	return accepted
}
func (o *testScreenOutput) Destroyed() bool        { return false }
func (o *testScreenOutput) WritableEnded() bool    { return false }
func (o *testScreenOutput) OnDrain(handler func()) { o.drain = handler }

type testScreenSource struct {
	refresh int
	release int
}

func (*testScreenSource) Input(string) <-chan error        { return nil }
func (*testScreenSource) Resize(int64, int64) <-chan error { return nil }
func (s *testScreenSource) Refresh()                       { s.refresh++ }
func (s *testScreenSource) Release()                       { s.release++ }

func decodeScreenChunk(t *testing.T, data string) orchd.ScreenChunk {
	t.Helper()
	var chunk orchd.ScreenChunk
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		t.Fatal(err)
	}
	return chunk
}

func TestScreenConnectionParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/screens.ts")
	out := &testScreenOutput{}
	connection := server.ScreenConnection(out)
	source := &testScreenSource{}
	connection.Open("a", source, 1)
	out.blockNext = true
	connection.Push("a", decodeScreenChunk(t, `{"kind":"data","data":"first"}`))
	connection.Push("a", decodeScreenChunk(t, `{"kind":"data","data":"queued"}`))
	out.drain()
	connection.Push("a", decodeScreenChunk(t, `{"kind":"snapshot","data":"fresh"}`))
	connection.Push("a", decodeScreenChunk(t, `{"kind":"end","reason":"closed"}`))
	connection.CloseAll()
	lines := make([]string, len(out.lines))
	for index, line := range out.lines {
		lines[index] = strings.TrimSuffix(line, "\n")
	}
	parity.Same(t, calls[0], map[string]any{
		"lines":    lines,
		"stats":    map[string]int{"refresh": source.refresh, "release": source.release},
		"attached": connection.Attached("a"),
	})
}
