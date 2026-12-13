package acp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// ID is a JSON-RPC request identifier kept as raw JSON so a string and number
// with the same visible digits remain distinct.
type ID struct{ raw json.RawMessage }

// IntID constructs an integer request identifier.
func IntID(n int64) ID {
	b, _ := json.Marshal(n)
	return ID{raw: b}
}

// StringID constructs a string request identifier.
func StringID(s string) ID {
	b, _ := json.Marshal(s)
	return ID{raw: b}
}

// String returns the identifier's JSON representation.
func (id ID) String() string { return string(id.raw) }

// MarshalJSON returns the original JSON representation of the identifier.
func (id ID) MarshalJSON() ([]byte, error) {
	if len(id.raw) == 0 || !json.Valid(id.raw) {
		return nil, errors.New("acp: invalid empty request id")
	}
	return id.raw, nil
}

// UnmarshalJSON stores a string, integer, or null request identifier.
func (id *ID) UnmarshalJSON(b []byte) error {
	if !json.Valid(b) {
		return errors.New("acp: invalid request id JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	switch v := value.(type) {
	case nil, string:
	case json.Number:
		if _, err := v.Int64(); err != nil {
			return fmt.Errorf("acp: request id must be an integer: %w", err)
		}
	default:
		return errors.New("acp: request id must be a string, integer, or null")
	}
	id.raw = append(id.raw[:0], b...)
	return nil
}

// Error is a JSON-RPC error object received from, or sent to, the peer.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Error formats the JSON-RPC error for Go's error interface.
func (e *Error) Error() string {
	if e == nil {
		return "acp: nil JSON-RPC error"
	}
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// Error codes defined by JSON-RPC and ACP.
const (
	// CodeParseError is returned when a message is not valid JSON.
	CodeParseError = -32700
	// CodeInvalidRequest is returned when a message is not a valid request.
	CodeInvalidRequest = -32600
	// CodeMethodNotFound is returned when a method is not implemented.
	CodeMethodNotFound = -32601
	// CodeInvalidParams is returned when request parameters are invalid.
	CodeInvalidParams = -32602
	// CodeInternalError is returned for an unexpected receiver failure.
	CodeInternalError = -32603
	// CodeRequestCancelled indicates that a request was cancelled.
	CodeRequestCancelled = -32800
	// CodeAuthRequired indicates that authentication is required.
	CodeAuthRequired = -32000
	// CodeResourceNotFound indicates that a requested resource does not exist.
	CodeResourceNotFound = -32002
	// CodeUnsupportedProtocol is SDK-defined; the ACP schema does not define it.
	CodeUnsupportedProtocol = -32022
)

// NewError constructs a JSON-RPC error, encoding data when possible.
func NewError(code int, message string, data any) *Error {
	e := &Error{Code: code, Message: message}
	if data != nil {
		if encoded, err := json.Marshal(data); err == nil {
			e.Data = encoded
		}
	}
	return e
}

// ErrMethodNotFound creates a method-not-found error for method.
func ErrMethodNotFound(method string) *Error {
	return NewError(CodeMethodNotFound, "Method not found: "+method, map[string]string{"method": method})
}

// ErrInvalidParams creates an invalid-params error with detail.
func ErrInvalidParams(detail string) *Error {
	return NewError(CodeInvalidParams, "Invalid params", map[string]string{"details": detail})
}

// ErrSessionNotFound creates a resource-not-found error for sessionID.
func ErrSessionNotFound(sessionID SessionID) *Error {
	return NewError(CodeResourceNotFound, "Session not found", map[string]SessionID{"sessionId": sessionID})
}

// ErrClosed is returned by calls made after a connection has closed.
var ErrClosed = errors.New("acp: connection closed")

// MessageTooLargeError indicates that an incoming message exceeded its limit.
type MessageTooLargeError struct{ Limit int }

// Error describes the configured message-size limit.
func (e *MessageTooLargeError) Error() string {
	return fmt.Sprintf("acp: message exceeds maximum size of %d bytes", e.Limit)
}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *ID             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`

	hasID     bool
	hasResult bool
	hasError  bool
}

type messageKind uint8

const (
	messageInvalid messageKind = iota
	messageRequest
	messageNotification
	messageSuccess
	messageFailure
)

func decodeMessage(data []byte) (message, messageKind, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return message{}, messageInvalid, err
	}
	if fields == nil {
		return message{}, messageInvalid, errors.New("acp: JSON-RPC message must be an object")
	}
	var msg message
	if value, ok := fields["jsonrpc"]; ok {
		if err := json.Unmarshal(value, &msg.JSONRPC); err != nil {
			return message{}, messageInvalid, err
		}
	}
	if msg.JSONRPC != "2.0" {
		return message{}, messageInvalid, errors.New("acp: jsonrpc must be \"2.0\"")
	}
	if value, ok := fields["id"]; ok {
		msg.hasID = true
		var id ID
		if err := id.UnmarshalJSON(value); err != nil {
			return message{}, messageInvalid, err
		}
		msg.ID = &id
	}
	if value, ok := fields["method"]; ok {
		if err := json.Unmarshal(value, &msg.Method); err != nil {
			return message{}, messageInvalid, err
		}
	}
	msg.Params = fields["params"]
	msg.Result, msg.hasResult = fields["result"]
	if value, ok := fields["error"]; ok {
		msg.hasError = true
		if err := json.Unmarshal(value, &msg.Error); err != nil {
			return message{}, messageInvalid, err
		}
	}
	if msg.Method != "" {
		if msg.hasID {
			return msg, messageRequest, nil
		}
		return msg, messageNotification, nil
	}
	if msg.hasID && msg.hasResult != msg.hasError {
		if msg.hasResult {
			return msg, messageSuccess, nil
		}
		return msg, messageFailure, nil
	}
	return msg, messageInvalid, errors.New("acp: invalid JSON-RPC message shape")
}
