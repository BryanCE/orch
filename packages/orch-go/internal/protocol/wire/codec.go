// Package protocol encodes and decodes orch RPC lines.
package wire

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// DecodeLine decodes one server line, returning nil for blank, malformed, or invalid input.
func DecodeLine(text string) Line {
	trimmed := js.Trim(text)
	if trimmed == "" {
		return nil
	}
	return parseRpcLine([]byte(trimmed))
}

// parseRpcLine accepts JSON that is a valid server line, or returns nil.
func parseRpcLine(data []byte) Line {
	var envelope map[string]json.RawMessage
	if json.Unmarshal(data, &envelope) != nil {
		return nil
	}
	var kind string
	if json.Unmarshal(envelope["kind"], &kind) != nil {
		return nil
	}
	switch kind {
	case "reply", "error":
		integerData, ok := withIntegerID(envelope, data)
		if !ok {
			return nil
		}
		if kind == "reply" {
			return decodedLine[ReplyLine](integerData)
		}
		return decodedLine[ErrorLine](integerData)
	case "event":
		return decodedLine[EventLine](data)
	case "delivery":
		return decodedLine[DeliveryLine](data)
	case "monitor":
		return decodedLine[MonitorLine](data)
	case "snapshot-required":
		return decodedLine[SnapshotRequiredLine](data)
	case "screen":
		return decodedLine[ScreenLine](data)
	}
	return nil
}

// decodedLine reads data as the line type L, and returns nil when data does not decode as L.
func decodedLine[L Line](data []byte) Line {
	var line L
	if json.Unmarshal(data, &line) != nil {
		return nil
	}
	return line
}

// withIntegerID returns the line with its id rewritten as an integer. A null id stays as it is.
func withIntegerID(envelope map[string]json.RawMessage, data []byte) ([]byte, bool) {
	id, present := envelope["id"]
	if !present {
		return nil, false
	}
	if bytes.Equal(id, []byte("null")) {
		return data, true
	}
	var number float64
	if json.Unmarshal(id, &number) != nil || !js.IsSafeInteger(number) {
		return nil, false
	}
	integerID, err := json.Marshal(int64(number))
	if err != nil {
		return nil, false
	}
	envelope["id"] = integerID
	rewritten, err := json.Marshal(envelope)
	if err != nil {
		return nil, false
	}
	return rewritten, true
}

// EncodeLine encodes a line and appends a newline.
func EncodeLine(line Line) string {
	data, err := json.Marshal(line)
	if err != nil {
		return ""
	}
	return string(data) + "\n"
}

// EncodeRawLine compacts a line already encoded as JSON and appends a newline.
func EncodeRawLine(raw json.RawMessage) string {
	var out bytes.Buffer
	if json.Compact(&out, raw) != nil {
		return string(raw) + "\n"
	}
	return out.String() + "\n"
}

// ErrorResponse builds an RPC error line.
func ErrorResponse(id orchd.Optional[int64], code orchd.ErrorCode, message string) orchd.ServerLineError {
	return orchd.ServerLineError{Kind: orchd.ErrorLineKind("error"), Id: id, Error: orchd.RPCError{Code: code, Message: message}}
}

// EncodeRequest encodes a request line and appends a newline.
// CallParams is the params of call as JSON, nil for a method that takes none. Each sender of a call
// encodes its params here.
func CallParams[R any](call Call[R]) (json.RawMessage, error) {
	if call.Params() == nil {
		return nil, nil
	}
	encoded, err := orchjson.Stringify(call.Params(), false)
	return json.RawMessage(encoded), err
}

func EncodeRequest(id int64, method string, params json.RawMessage, once orchd.Optional[string]) string {
	var out bytes.Buffer
	out.WriteString(`{"id":`)
	idBytes, _ := json.Marshal(id)
	out.Write(idBytes)
	out.WriteString(`,"method":`)
	methodBytes, _ := json.Marshal(method)
	out.Write(methodBytes)
	if len(params) != 0 {
		out.WriteString(`,"params":`)
		out.Write(params)
	}
	if once.Set {
		onceBytes, _ := json.Marshal(once.Value)
		out.WriteString(`,"once":`)
		out.Write(onceBytes)
	}
	out.WriteString("}\n")
	return out.String()
}

// isRPCMethod reports whether method names an RPC method.
func isRPCMethodName(method string) bool {
	return slices.ContainsFunc(orchd.Routes, func(route orchd.Route) bool { return string(route.Method) == method })
}

// Request is one parsed request line; Params is the method's params as its schema outputs them.
type Request struct {
	ID     orchd.Optional[int64]  `json:"id"`
	Method string                 `json:"method"`
	Params json.RawMessage        `json:"params,omitempty"`
	Once   orchd.Optional[string] `json:"once,omitzero"`
}

// ParseRequest parses a request line into a Request, or into the error line that refuses it.
func ParseRequest(line string, schemas schemas) (Request, *orchd.ServerLineError) {
	if !json.Valid([]byte(line)) {
		return Request{}, refusal(orchd.Optional[int64]{}, "INVALID_REQUEST", "Malformed JSON request")
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal([]byte(line), &raw) != nil || raw == nil {
		return Request{}, refusal(orchd.Optional[int64]{}, "INVALID_REQUEST", "Request must be a JSON object")
	}
	id, refused := requestID(raw)
	if refused != nil {
		return Request{}, refused
	}
	method, refused := requestMethod(raw, id)
	if refused != nil {
		return Request{}, refused
	}
	once, refused := requestOnce(raw, id)
	if refused != nil {
		return Request{}, refused
	}
	if !isRPCMethodName(method) {
		return Request{}, refusal(id, "METHOD_NOT_FOUND", fmt.Sprintf("Unknown method: %s", method))
	}
	params, err := schemas.Params(method, raw["params"])
	if err != nil {
		return Request{}, refusal(id, "INVALID_PARAMS", err.Error())
	}
	return Request{ID: id, Method: method, Params: params, Once: once}, nil
}

// requestID reads the id of a request: absent when it is absent or null.
func requestID(raw map[string]json.RawMessage) (orchd.Optional[int64], *orchd.ServerLineError) {
	id, present := raw["id"]
	if !present || bytes.Equal(id, []byte("null")) {
		return orchd.Optional[int64]{}, nil
	}
	var number int64
	if json.Unmarshal(id, &number) != nil || number > js.MaxSafeInteger || number < -js.MaxSafeInteger {
		return orchd.Optional[int64]{}, refusal(orchd.Optional[int64]{}, "INVALID_REQUEST", "Request id must be a number or null")
	}
	return orchd.Some(number), nil
}

// requestMethod reads the method name of a request, which must be a non-empty string.
func requestMethod(raw map[string]json.RawMessage, id orchd.Optional[int64]) (string, *orchd.ServerLineError) {
	methodRaw, present := raw["method"]
	var method string
	if !present || json.Unmarshal(methodRaw, &method) != nil || method == "" {
		return "", refusal(id, "INVALID_REQUEST", "Request method must be a non-empty string")
	}
	return method, nil
}

// requestOnce reads the optional once key of a request, which must be a string when present.
func requestOnce(raw map[string]json.RawMessage, id orchd.Optional[int64]) (orchd.Optional[string], *orchd.ServerLineError) {
	text, present := raw["once"]
	if !present {
		return orchd.Optional[string]{}, nil
	}
	var tag string
	if json.Unmarshal(text, &tag) != nil {
		return orchd.Optional[string]{}, refusal(id, "INVALID_REQUEST", "Request once must be a string")
	}
	return orchd.Some(tag), nil
}

func refusal(id orchd.Optional[int64], code, message string) *orchd.ServerLineError {
	line := orchd.ServerLineError(ErrorResponse(id, orchd.ErrorCode(code), message))
	return &line
}
