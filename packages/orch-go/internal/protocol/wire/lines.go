// Package protocol provides helpers for RPC stream methods.
package wire

// RPC_STREAMS is the set of method names that stream lines after their reply.
var RPC_STREAMS = map[string]struct{}{
	"subscribe-events":   {},
	"watch":              {},
	"attach":             {},
	"attach-screen":      {},
	"host-authorize":     {},
	"peer-attach-screen": {},
}

// IsStreamMethod reports whether method streams lines after its reply.
func IsStreamMethod(method string) bool {
	_, ok := RPC_STREAMS[method]
	return ok
}
