package handlers

import (
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// RefuseChained rejects a linked host asking this orchd to reach another host.
func RefuseChained(context types.RpcRequestContext, host string) error {
	if context.Peer != nil {
		return fmt.Errorf("a linked host's orchd cannot ask this one to reach %s", host)
	}
	return nil
}
