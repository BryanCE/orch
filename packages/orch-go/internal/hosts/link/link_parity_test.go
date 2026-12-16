package link_test

import (
	"bytes"
	"io"
)

type linkParityProcess struct {
	stdin  bytes.Buffer
	stdout io.Reader
	stderr io.Reader
	exited chan *int64
}

func (p *linkParityProcess) Stdin() io.Writer      { return &p.stdin }
func (p *linkParityProcess) Stdout() io.Reader     { return p.stdout }
func (p *linkParityProcess) Stderr() io.Reader     { return p.stderr }
func (p *linkParityProcess) Exited() <-chan *int64 { return p.exited }
func (p *linkParityProcess) Kill() error           { return nil }
