package protocol

import (
	"encoding/json"
	"fmt"
	"slices"
)

// The wire is newline-delimited JSON, one message per line, as src/daemon/client/wire.ts frames
// it. A request is {id, method, params, once}; orchd answers {id, result} or {id, error}.

// Call is one method, typed by its params and result. The generated CallX values are the only
// ones there are.
type Call[P, R any] struct{ Method Method }

// Request is the request line for this method, newline included. A method that takes no params
// sends no params key.
func (c Call[P, R]) Request(id int64, params P) ([]byte, error) {
	line := struct {
		ID     int64  `json:"id"`
		Method Method `json:"method"`
		Params any    `json:"params,omitempty"`
	}{ID: id, Method: c.Method}
	if _, none := any(params).(NoParams); !none {
		line.Params = params
	}
	data, err := json.Marshal(line)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.Method, err)
	}
	return append(data, '\n'), nil
}

// Params reads a request's params as this method's.
func (c Call[P, R]) Params(raw json.RawMessage) (P, error) {
	var params P
	if _, none := any(params).(NoParams); none {
		return params, nil
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return params, fmt.Errorf("%s params: %w", c.Method, err)
	}
	return params, nil
}

// Result reads a reply's result as this method's.
func (c Call[P, R]) Result(raw json.RawMessage) (R, error) {
	var result R
	if err := json.Unmarshal(raw, &result); err != nil {
		return result, fmt.Errorf("%s result: %w", c.Method, err)
	}
	return result, nil
}

// Request is a request line as orchd reads it, before its params are read as the method's.
type Request struct {
	// ID is null for a request that wants no reply.
	ID     *int64
	Method Method
	Params json.RawMessage
	// Once is the receipt key of a request the sender may repeat; "" when there is none.
	Once string
}

// RPCError is an error reply's error.
type RPCError struct {
	Code    ErrorCode       `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitzero"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// ParseRequest reads one request line. A line that is not a request is answered with the error
// wire.ts answers it with.
func ParseRequest(line []byte) (Request, *RPCError) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil {
		if json.Valid(line) {
			return Request{}, &RPCError{Code: ErrorCodeInvalidRequest, Message: "Request must be a JSON object"}
		}
		return Request{}, &RPCError{Code: ErrorCodeInvalidRequest, Message: "Malformed JSON request"}
	}
	var request Request
	if raw, ok := fields["id"]; ok && string(raw) != "null" {
		var id int64
		if err := json.Unmarshal(raw, &id); err != nil {
			return Request{}, &RPCError{Code: ErrorCodeInvalidRequest, Message: "Request id must be a number or null"}
		}
		request.ID = &id
	}
	var method string
	if err := json.Unmarshal(fields["method"], &method); err != nil {
		return request, &RPCError{Code: ErrorCodeInvalidRequest, Message: "Request method must be a non-empty string"}
	}
	if !slices.Contains(Method("").Values(), Method(method)) {
		return request, &RPCError{Code: ErrorCodeMethodNotFound, Message: "Unknown method: " + method}
	}
	request.Method = Method(method)
	if raw, ok := fields["once"]; ok {
		if err := json.Unmarshal(raw, &request.Once); err != nil {
			return request, &RPCError{Code: ErrorCodeInvalidRequest, Message: "Request once must be a string"}
		}
	}
	request.Params = fields["params"]
	return request, nil
}

// Reply is the reply line to a request, newline included.
func Reply(id *int64, result any) ([]byte, error) {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(ReplyLine{Kind: LitReply{}, ID: id, Result: resultJSON})
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ErrorReply is the error line to a request, newline included.
func ErrorReply(id *int64, rpcError *RPCError) ([]byte, error) {
	data, err := json.Marshal(ErrorLine{
		Kind: LitError{},
		ID:   id,
		Error: ErrorLineError{
			Code:    rpcError.Code,
			Message: rpcError.Message,
			Data:    rpcError.Data,
		},
	})
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
