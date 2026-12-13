package acp

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadLineFraming(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
		eof   bool
	}{
		{name: "newline", input: "{\"x\":1}\n", want: "{\"x\":1}"},
		{name: "crlf", input: "{\"x\":1}\r\n", want: "{\"x\":1}\r"},
		{name: "unterminated", input: "last", want: "last", eof: true},
		{name: "empty", input: "", eof: true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			reader := newLineReader(strings.NewReader(test.input), 32)
			got, err := reader.readLine()
			if string(got) != test.want {
				t.Fatalf("readLine() = %q, want %q", got, test.want)
			}
			if test.eof != errors.Is(err, io.EOF) {
				t.Fatalf("readLine() error = %v, eof = %v", err, test.eof)
			}
		})
	}
}

func TestReadLineAcrossBufferAndLimit(t *testing.T) {
	reader := newLineReader(strings.NewReader(strings.Repeat("x", bufio.MaxScanTokenSize+20)+"\n"), bufio.MaxScanTokenSize+30)
	line, err := reader.readLine()
	if err != nil || len(line) != bufio.MaxScanTokenSize+20 {
		t.Fatalf("long line length = %d, err = %v", len(line), err)
	}
	reader = newLineReader(strings.NewReader("12345\n"), 4)
	_, err = reader.readLine()
	var tooLarge *MessageTooLargeError
	if !errors.As(err, &tooLarge) || tooLarge.Limit != 4 {
		t.Fatalf("oversized line error = %v", err)
	}
}

func TestTrimAndParseLine(t *testing.T) {
	cases := []struct {
		line    string
		kind    messageKind
		wantErr error
	}{
		{line: " \t\r\n"},
		{line: "{\"jsonrpc\":\"2.0\",\"method\":\"x\",\"params\":{}}", kind: messageNotification},
		{line: "[]", wantErr: errInvalidBatch},
		{line: "1", wantErr: errInvalidJSONValue},
		{line: "not-json", wantErr: io.ErrUnexpectedEOF},
	}
	for _, test := range cases {
		_, kind, blank, err := parseLine([]byte(test.line))
		if blank != (test.line == " \t\r\n") || kind != test.kind {
			t.Fatalf("parseLine(%q) blank=%v kind=%v", test.line, blank, kind)
		}
		if test.wantErr != nil && err == nil {
			t.Fatalf("parseLine(%q) missing error", test.line)
		}
	}
}

func TestLineWriterSerializesAndTerminates(t *testing.T) {
	var output bytes.Buffer
	writer := newLineWriter(&output)
	if err := writer.write(map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "{\"n\":1}\n" {
		t.Fatalf("write = %q", got)
	}
}
