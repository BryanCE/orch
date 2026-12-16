// Package output is a command's standard output: a writer that keeps the first write that failed, so
// the command line reports it once the command has ended. Each write site prints, and the boundary
// checks once.
package output

import (
	"fmt"
	"io"
	"sync"
)

// Output writes to its target and keeps the first write error.
type Output struct {
	to  io.Writer
	mu  sync.Mutex
	err error
}

// New is an Output that writes to to.
func New(to io.Writer) *Output { return &Output{to: to} }

// Write writes p, and keeps the error when it is the first one.
func (o *Output) Write(p []byte) (int, error) {
	n, err := o.target().Write(p)
	o.keep(n, err)
	return n, err
}

// Print writes text and keeps its error.
func (o *Output) Print(text string) { o.keep(io.WriteString(o.target(), text)) }

// Redirect sends later writes to to and returns the writer it had.
func (o *Output) Redirect(to io.Writer) io.Writer {
	o.mu.Lock()
	defer o.mu.Unlock()
	previous := o.to
	o.to = to
	return previous
}

// Err is the first write error, or nil.
func (o *Output) Err() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.err
}

// target is the writer the output sends to now.
func (o *Output) target() io.Writer {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.to
}

// keep holds err when it is the first write error.
func (o *Output) keep(_ int, err error) {
	if err == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.err == nil {
		o.err = fmt.Errorf("write to standard output: %w", err)
	}
}
