// Package pty is the PTY provider: it runs a program inside a pseudo-terminal this process
// holds. The TypeScript side reaches a native module for this; here it is the operating system's
// own calls, so orchd carries no extra library for it.
package pty

import (
	"context"
	"sync"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Provider is the PTY provider of this build's operating system.
func Provider() types.PtyProvider { return provider{} }

type provider struct{}

func (provider) Spawn(ctx context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	return spawn(ctx, request)
}

// readChunk is how many bytes one read of a PTY takes at most.
const readChunk = 4096

// listeners holds what a PTY tells its owner: the text its program prints and how it ended.
// Text printed and an exit that happen before a listener is set wait for it, so an owner that
// sets its listeners right after the spawn misses nothing.
type listeners struct {
	mu      sync.Mutex
	data    []func(string)
	exit    []func(types.PtyExit)
	pending []string
	exited  *types.PtyExit
	partial []byte
}

func (l *listeners) onData(listener func(string)) {
	l.mu.Lock()
	pending := l.pending
	l.pending = nil
	l.data = append(l.data, listener)
	l.mu.Unlock()
	for _, text := range pending {
		listener(text)
	}
}

func (l *listeners) onExit(listener func(types.PtyExit)) {
	l.mu.Lock()
	exited := l.exited
	l.exit = append(l.exit, listener)
	l.mu.Unlock()
	if exited != nil {
		listener(*exited)
	}
}

// emit hands printed bytes to the data listeners as text. A character split across two reads is
// held back until its last byte arrives.
func (l *listeners) emit(chunk []byte) {
	l.mu.Lock()
	bytes := append(l.partial, chunk...)
	cut := len(bytes)
	for back := 1; back <= utf8.UTFMax && back <= len(bytes); back++ {
		start := len(bytes) - back
		if utf8.RuneStart(bytes[start]) {
			if !utf8.FullRune(bytes[start:]) {
				cut = start
			}
			break
		}
	}
	text := string(bytes[:cut])
	l.partial = append([]byte(nil), bytes[cut:]...)
	targets := append([]func(string) nil, l.data...)
	if len(targets) == 0 && text != "" {
		l.pending = append(l.pending, text)
	}
	l.mu.Unlock()
	if text == "" {
		return
	}
	for _, listener := range targets {
		listener(text)
	}
}

func (l *listeners) finish(exit types.PtyExit) {
	l.mu.Lock()
	l.exited = &exit
	targets := append([]func(types.PtyExit) nil, l.exit...)
	l.mu.Unlock()
	for _, listener := range targets {
		listener(exit)
	}
}
