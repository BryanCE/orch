// Package lines provides helpers for RPC stream methods.
package lines

// IsStreamMethod reports whether method streams lines after its reply.
func IsStreamMethod(method string) bool {
	switch method {
	case "subscribe-events", "watch", "attach", "attach-screen", "host-authorize", "peer-attach-screen":
		return true
	default:
		return false
	}
}
