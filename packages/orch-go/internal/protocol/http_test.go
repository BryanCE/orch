package protocol_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestHTTPParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/protocol/http.ts") {
		switch call.Fn {
		case "STATUS_BY_CODE":
			parity.Same(t, call, orchd.StatusByCode)
		case "METHOD_ERROR_CODES":
			parity.Same(t, call, orchd.MethodsByCode)
		case "CALLER_HEADER":
			parity.Same(t, call, protocol.CallerHeader)
		case "CONTENT_TYPES":
			parity.Same(t, call, map[string]string{"lines": orchd.ContentTypesLines, "json": orchd.ContentTypesJSON})
		default:
			t.Errorf("unknown parity constant %q", call.Fn)
		}
	}
}
