package client_test

import (
	"strings"
)

type serveOutput struct {
	output   strings.Builder
	received chan struct{}
}

func (w *serveOutput) Write(p []byte) (int, error) {
	n, err := w.output.Write(p)
	if n > 0 {
		select {
		case w.received <- struct{}{}:
		default:
		}
	}
	return n, err
}
