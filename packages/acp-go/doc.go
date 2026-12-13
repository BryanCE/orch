// Package acp implements the client side of the Agent Client Protocol (ACP).
//
// It targets protocol version 1 and stable schema version 1.31.0. The package
// provides JSON-RPC wire types and, as its connection layer is added, preserves
// the arrival order of incoming notifications before releasing later responses.
package acp
