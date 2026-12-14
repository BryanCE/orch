package protocol

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHTTPParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/http.ts") {
		switch call.Fn {
		case "STATUS_BY_CODE":
			parity.Same(t, call, STATUS_BY_CODE)
		case "METHOD_ERROR_CODES":
			parity.Same(t, call, method_error_codes)
		case "CALLER_HEADER":
			parity.Same(t, call, CallerHeader)
		case "CONTENT_TYPES":
			parity.Same(t, call, ContentTypes)
		default:
			t.Errorf("unknown parity constant %q", call.Fn)
		}
	}
}
