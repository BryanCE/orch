package acp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

// DefaultMaxMessageBytes matches the TypeScript SDK's NDJSON limit.
const DefaultMaxMessageBytes = 32 << 20

type lineReader struct {
	// source is the stream the reader was given, kept so the connection can close it.
	source io.Reader
	r      *bufio.Reader
	limit  int
}

func newLineReader(r io.Reader, limit int) *lineReader {
	return &lineReader{source: r, r: bufio.NewReader(r), limit: limit}
}

func (r *lineReader) readLine() ([]byte, error) {
	var line []byte
	for {
		part, err := r.r.ReadSlice('\n')
		if len(line)+len(part) > r.limit+1 {
			return nil, &MessageTooLargeError{Limit: r.limit}
		}
		line = append(line, part...)
		if err == nil {
			line = line[:len(line)-1]
			if len(line) > r.limit {
				return nil, &MessageTooLargeError{Limit: r.limit}
			}
			return line, nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if errors.Is(err, io.EOF) && len(line) > 0 {
			if len(line) > r.limit {
				return nil, &MessageTooLargeError{Limit: r.limit}
			}
			return line, io.EOF
		}
		return nil, err
	}
}

type lineWriter struct {
	w  io.Writer
	mu sync.Mutex
}

func newLineWriter(w io.Writer) *lineWriter { return &lineWriter{w: w} }

func (w *lineWriter) write(value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.w.Write(data)
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

func trimLine(line []byte) []byte {
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	return bytes.TrimSpace(line)
}

func invalidLineResponse(code int, message string, data json.RawMessage) map[string]any {
	response := map[string]any{
		"jsonrpc": "2.0",
		"id":      nil,
		"error":   &Error{Code: code, Message: message},
	}
	if data != nil {
		response["error"] = &Error{Code: code, Message: message, Data: data}
	}
	return response
}

func parseLine(line []byte) (message, messageKind, bool, error) {
	line = trimLine(line)
	if len(line) == 0 {
		return message{}, messageInvalid, true, nil
	}
	var value any
	if err := json.Unmarshal(line, &value); err != nil {
		return message{}, messageInvalid, false, err
	}
	if _, isArray := value.([]any); isArray {
		return message{}, messageInvalid, false, errInvalidBatch
	}
	if _, isObject := value.(map[string]any); !isObject {
		return message{}, messageInvalid, false, errInvalidJSONValue
	}
	msg, kind, err := decodeMessage(line)
	if err != nil {
		return message{}, messageInvalid, false, errInvalidMessageShape
	}
	return msg, kind, false, nil
}

var (
	errInvalidBatch        = errors.New("acp: JSON-RPC batches are not supported")
	errInvalidJSONValue    = errors.New("acp: JSON-RPC message must be an object")
	errInvalidMessageShape = errors.New("acp: invalid JSON-RPC message shape")
)

func writeReadError(writer *lineWriter, err error, line []byte) error {
	var tooLarge *MessageTooLargeError
	if errors.As(err, &tooLarge) {
		return err
	}
	if errors.Is(err, errInvalidBatch) {
		return writer.write(invalidLineResponse(CodeInvalidRequest, "Invalid request: JSON-RPC batches are not supported", nil))
	}
	if errors.Is(err, errInvalidJSONValue) {
		return writer.write(invalidLineResponse(CodeInvalidRequest, "Invalid request", json.RawMessage(trimLine(line))))
	}
	if errors.Is(err, errInvalidMessageShape) {
		return writer.write(invalidLineResponse(CodeInvalidRequest, "Invalid request", nil))
	}
	if err != nil {
		return writer.write(invalidLineResponse(CodeParseError, "Parse error", nil))
	}
	return nil
}
