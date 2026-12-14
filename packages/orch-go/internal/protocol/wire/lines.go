// Package protocol provides helpers for RPC stream methods.
package wire

// rpc_streams is the set of method names that stream lines after their reply.
var rpc_streams = map[string]struct{}{
	"subscribe-events":   {},
	"watch":              {},
	"attach":             {},
	"attach-screen":      {},
	"host-authorize":     {},
	"peer-attach-screen": {},
}

// IsStreamMethod reports whether method streams lines after its reply.
func IsStreamMethod(method string) bool {
	_, ok := rpc_streams[method]
	return ok
}
