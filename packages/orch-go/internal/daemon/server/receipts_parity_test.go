package server_test

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestReceiptsParity(t *testing.T) {
	calls := parity.Calls(t, "scripts/parity/daemon/server/receipts.ts", t.TempDir())
	receipts := server.NewReceipts(func() float64 { return 10 }, func() time.Time { return time.UnixMilli(1) })
	for index, call := range calls {
		t.Run(call.Fn+strconv.Itoa(index), func(t *testing.T) {
			switch call.Fn {
			case "once":
				id := parity.Arg[string](t, call, 0)
				value := parity.Arg[string](t, call, 1)
				got, err := receipts.Once(id, func() (json.RawMessage, error) { return json.Marshal(value) })
				parity.SameResult(t, call, got, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
