// Package protocol encodes and decodes orch RPC lines.
package wire

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// DecodeLine decodes one server line, returning nil for blank, malformed, or invalid input.
func DecodeLine(text string) Line {
	trimmed := js.Trim(text)
	if trimmed == "" {
		return nil
	}
	var value any
	if json.Unmarshal([]byte(trimmed), &value) != nil {
		return nil
	}
	return ParseRpcLine(value)
}

// ParseRpcLine accepts a value that is a valid server line, or returns nil.
func ParseRpcLine(value any) Line {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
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
		id, present := envelope["id"]
		if !present {
			return nil
		}
		if !bytes.Equal(id, []byte("null")) {
			var number float64
			if json.Unmarshal(id, &number) != nil || !js.IsSafeInteger(number) {
				return nil
			}
			integer := int64(number)
			id, err = json.Marshal(integer)
			if err != nil {
				return nil
			}
			envelope["id"] = id
			data, err = json.Marshal(envelope)
			if err != nil {
				return nil
			}
		}
		if kind == "reply" {
			var line orchd.ServerLineReply
			if json.Unmarshal(data, &line) == nil {
				return ReplyLine(line)
			}
		} else {
			var line orchd.ServerLineError
			if json.Unmarshal(data, &line) == nil {
				return ErrorLine(line)
			}
		}
	case "event":
		var line orchd.SubscribeEventsLineEvent
		if json.Unmarshal(data, &line) == nil {
			return EventLine(line)
		}
	case "delivery":
		var line orchd.ServerLineDelivery
		if json.Unmarshal(data, &line) == nil {
			return DeliveryLine(line)
		}
	case "monitor":
		var line orchd.WatchLineMonitor
		if json.Unmarshal(data, &line) == nil {
			return MonitorLine(line)
		}
	case "snapshot-required":
		var line orchd.WatchLineSnapshotRequired
		if json.Unmarshal(data, &line) == nil {
			return SnapshotRequiredLine(line)
		}
	case "screen":
		var line orchd.ServerLineScreen
		if json.Unmarshal(data, &line) == nil {
			return ScreenLine(line)
		}
	}
	return nil
}

// EncodeLine encodes a line and appends a newline.
func EncodeLine(line any) string {
	if raw, ok := line.(json.RawMessage); ok {
		var out bytes.Buffer
		if json.Compact(&out, raw) != nil {
			return string(raw) + "\n"
		}
		return out.String() + "\n"
	}
	data, err := json.Marshal(line)
	if err != nil {
		return ""
	}
	return string(data) + "\n"
}

// ErrorResponse builds an RPC error line.
func ErrorResponse(id *int64, code orchd.ErrorCode, message string) orchd.ServerLineError {
	return orchd.ServerLineError{Kind: orchd.ErrorLineKind("error"), Id: id, Error: orchd.RPCError{Code: code, Message: message}}
}

// EncodeRequest encodes a request line and appends a newline.
func EncodeRequest(id int64, method string, params json.RawMessage, once *string) string {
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
	if once != nil {
		onceBytes, _ := json.Marshal(*once)
		out.WriteString(`,"once":`)
		out.Write(onceBytes)
	}
	out.WriteString("}\n")
	return out.String()
}

// isRPCMethod reports whether method names an RPC method.
func IsRPCMethodName(method string) bool {
	switch method {
	case "daemon-status", "subscribe-events", "watch", "environment-labels", "peer-view", "notify", "report-status", "report-result", "report-prompt", "report-harness-event", "tool-gate", "command-lock", "command-unlock", "enqueue", "status", "attach", "dispatch", "message", "set-model", "lifecycle", "settings-reload", "settings-read", "settings-write", "skills-install", "prompt-entries", "harness-catalogues", "catalogue-refresh", "admit-model", "harness-files-sync", "doctor", "setup-prerequisites", "setup-install", "setup-integrate", "notifier-probe", "plexers-available", "notify-test", "clear-session", "abort", "spawn-headless", "spawn", "council-convene", "council-round", "council-message", "council-close", "council-scores", "tile", "tab", "agent-closed", "adopt-agent", "detach", "adopt", "rename", "reap", "reap-candidates", "reclaim", "set-handle", "spaces", "space-focus", "space-create", "space-rename", "space-delete", "grants", "hosts", "host-check", "host-forget", "host-scan", "host-trust", "host-key", "host-authorize", "peer-alive", "peer-drive", "peer-read", "peer-questions", "peer-grants", "peer-grant", "peer-status", "agent-read", "agent-pane", "agent-wait", "reviews", "agent-worktree", "peer-worktree", "end-streams", "attach-screen", "peer-attach-screen", "screen-input", "screen-resize", "screen-detach", "grant", "grant-challenge", "grant-test", "grant-signed", "grant-signer", "grant-signer-set", "queue-list", "queue-cancel", "queue-edit", "queue-take-on", "queue-reap", "queue-intake", "clean", "fleet", "capacity", "runs", "run", "agent-status", "process-live", "resolve-target", "self", "resolve-lifecycle", "close-targets", "owned-agents", "orphans", "orchs", "orch-pair", "orch-unpair", "mail-text", "question", "drop-question", "await-answer", "await-pushes", "questions", "ack", "control-outcome", "reload", "update-check", "update", "register-session", "claim-identity", "peer-hello":
		return true
	default:
		return false
	}
}

// ParseRequest parses a request line. The request it returns carries the params as the method's
// schema outputs them.
func ParseRequest(line string, schemas Schemas) any {
	if !json.Valid([]byte(line)) {
		return ErrorResponse(nil, orchd.ErrorCode("INVALID_REQUEST"), "Malformed JSON request")
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal([]byte(line), &raw) != nil || raw == nil {
		return ErrorResponse(nil, orchd.ErrorCode("INVALID_REQUEST"), "Request must be a JSON object")
	}
	id, idPresent := raw["id"]
	idPtr := (*int64)(nil)
	if idPresent {
		if bytes.Equal(id, []byte("null")) {
			idPtr = nil
		} else {
			var n int64
			if json.Unmarshal(id, &n) != nil || n > js.MaxSafeInteger || n < -js.MaxSafeInteger {
				return ErrorResponse(nil, orchd.ErrorCode("INVALID_REQUEST"), "Request id must be a number or null")
			}
			idPtr = &n
		}
	}
	methodRaw, present := raw["method"]
	var method string
	if !present || json.Unmarshal(methodRaw, &method) != nil || method == "" {
		return ErrorResponse(idPtr, orchd.ErrorCode("INVALID_REQUEST"), "Request method must be a non-empty string")
	}
	if once, ok := raw["once"]; ok {
		var value string
		if json.Unmarshal(once, &value) != nil {
			return ErrorResponse(idPtr, orchd.ErrorCode("INVALID_REQUEST"), "Request once must be a string")
		}
	}
	if !IsRPCMethodName(method) {
		return ErrorResponse(idPtr, orchd.ErrorCode("METHOD_NOT_FOUND"), fmt.Sprintf("Unknown method: %s", method))
	}
	params, err := schemas.Params(method, raw["params"])
	if err != nil {
		return ErrorResponse(idPtr, orchd.ErrorCode("INVALID_PARAMS"), err.Error())
	}
	request := map[string]any{"id": idPtr, "method": method}
	if params != nil {
		request["params"] = json.RawMessage(params)
	}
	if once, ok := raw["once"]; ok {
		var value string
		_ = json.Unmarshal(once, &value)
		request["once"] = value
	}
	return request
}
