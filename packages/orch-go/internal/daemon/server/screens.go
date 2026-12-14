package server

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ScreenOutput is the writable connection receiving screen lines.
type ScreenOutput interface {
	Write(data string) bool
	Destroyed() bool
	WritableEnded() bool
	OnDrain(handler func())
}

type attachedScreen struct {
	source     types.ScreenSource
	stale      bool
	refreshing bool
}

type queuedScreen struct {
	key     string
	kind    orchd.ScreenChunkKind
	encoded string
	bytes   int
}

type screens struct {
	out         ScreenOutput
	attached    map[string]*attachedScreen
	queue       []queuedScreen
	queuedBytes int
	limitBytes  int
	blocked     bool
}

// ScreenConnection manages the screens attached to one connection writing to out.
func ScreenConnection(out ScreenOutput) types.ScreenConnection {
	s := &screens{out: out, attached: make(map[string]*attachedScreen)}
	out.OnDrain(s.drain)
	return s
}

func (s *screens) dequeue(keep func(queuedScreen) bool) {
	kept := make([]queuedScreen, 0, len(s.queue))
	s.queuedBytes = 0
	for _, entry := range s.queue {
		if keep(entry) {
			kept = append(kept, entry)
			s.queuedBytes += entry.bytes
		}
	}
	s.queue = kept
}

func (s *screens) write(encoded string) {
	if s.out.Destroyed() || s.out.WritableEnded() {
		return
	}
	s.blocked = !s.out.Write(encoded)
}

func (s *screens) overflow() {
	for _, entry := range s.queue {
		if screen := s.attached[entry.key]; screen != nil && entry.kind != orchd.ScreenChunkKindEnd {
			screen.stale = true
		}
	}
	s.dequeue(func(entry queuedScreen) bool { return entry.kind == orchd.ScreenChunkKindEnd })
}

func (s *screens) refreshStale() {
	for _, screen := range s.attached {
		if screen.stale && !screen.refreshing {
			screen.refreshing = true
			screen.source.Refresh()
		}
	}
}

func (s *screens) drain() {
	s.blocked = false
	for !s.blocked && len(s.queue) > 0 {
		entry := s.queue[0]
		s.queue = s.queue[1:]
		s.queuedBytes -= entry.bytes
		s.write(entry.encoded)
	}
	if !s.blocked {
		s.refreshStale()
	}
}

func (s *screens) release(key string) {
	screen := s.attached[key]
	if screen == nil {
		return
	}
	delete(s.attached, key)
	s.dequeue(func(entry queuedScreen) bool { return entry.key != key })
	screen.source.Release()
}

func (s *screens) Open(key string, source types.ScreenSource, queueBytes int64) {
	s.release(key)
	s.limitBytes = int(queueBytes)
	s.attached[key] = &attachedScreen{source: source}
}

func screenChunkKind(chunk orchd.ScreenChunk) orchd.ScreenChunkKind {
	kind, err := chunk.Kind()
	if err != nil {
		return ""
	}
	return kind
}

func (s *screens) Push(key string, chunk orchd.ScreenChunk) {
	screen := s.attached[key]
	if screen == nil {
		return
	}
	kind := screenChunkKind(chunk)
	if kind == orchd.ScreenChunkKindData && screen.stale {
		return
	}
	if kind == orchd.ScreenChunkKindSnapshot {
		screen.stale = false
		screen.refreshing = false
		s.dequeue(func(entry queuedScreen) bool { return entry.key != key })
	}
	if kind == orchd.ScreenChunkKindEnd {
		delete(s.attached, key)
	}
	encoded := wire.EncodeLine(struct {
		Kind  string            `json:"kind"`
		Key   string            `json:"key"`
		Chunk orchd.ScreenChunk `json:"chunk"`
	}{Kind: "screen", Key: key, Chunk: chunk})
	if !s.blocked && len(s.queue) == 0 {
		s.write(encoded)
		return
	}
	entry := queuedScreen{key: key, kind: kind, encoded: encoded, bytes: len([]byte(encoded))}
	s.queue = append(s.queue, entry)
	s.queuedBytes += entry.bytes
	if s.queuedBytes > s.limitBytes {
		s.overflow()
	}
}

func (s *screens) Source(key string) (types.ScreenSource, error) {
	screen := s.attached[key]
	if screen == nil {
		return nil, fmt.Errorf("this connection is not attached to %s's screen", key)
	}
	return screen.source, nil
}

func (s *screens) Attached(key string) bool { return s.attached[key] != nil }
func (s *screens) Close(key string)         { s.release(key) }

func (s *screens) CloseAll() {
	keys := make([]string, 0, len(s.attached))
	for key := range s.attached {
		keys = append(keys, key)
	}
	for _, key := range keys {
		s.release(key)
	}
}
