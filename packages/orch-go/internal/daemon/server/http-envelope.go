// Package server handles daemon server HTTP protocol envelopes.
package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

// CallResponse is the one-reply result or error carried by a REST call.
type CallResponse struct {
	Kind   string          `json:"kind"`
	Result json.RawMessage `json:"result"`
	Error  *orchd.RPCError `json:"error,omitempty"`
}

// CallAnswer formats the whole HTTP response to a one-reply call.
func CallAnswer(response CallResponse) (string, error) {
	var status int
	var encoded []byte
	var err error
	switch response.Kind {
	case "reply":
		status = http.StatusOK
		encoded = response.Result
		if len(encoded) == 0 {
			encoded = []byte("null")
		}
	case "error":
		if response.Error == nil {
			return "", fmt.Errorf("error response has no error")
		}
		var found bool
		status, found = protocol.STATUS_BY_CODE[string(response.Error.Code)]
		if !found {
			return "", fmt.Errorf("unknown RPC error code %q", response.Error.Code)
		}
		encoded, err = json.Marshal(response.Error)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported reply line kind %q", response.Kind)
	}
	statusText := http.StatusText(status)
	if statusText == "" {
		return "", fmt.Errorf("unknown HTTP status %d", status)
	}
	return fmt.Sprintf("HTTP/1.1 %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, statusText, orchd.ContentTypesJSON, len(encoded), encoded), nil
}
