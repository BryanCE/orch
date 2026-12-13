package wire

import (
	"encoding/json"
	"fmt"
)

// DaemonResult parses the daemon's reply at the socket seam before the client trusts its result. It
// returns the result as the method's schema outputs it.
func DaemonResult(method string, value json.RawMessage, schemas Schemas) (json.RawMessage, error) {
	result, err := schemas.Result(method, value)
	if err != nil {
		return nil, fmt.Errorf("%s: orchd answered a result that is not its schema: %s", method, err)
	}
	return result, nil
}

// IsRPCMethod reports whether value names an RPC method.
func IsRPCMethod(value any) bool {
	method, ok := value.(string)
	if !ok {
		return false
	}
	return IsRPCMethodName(method)
}
