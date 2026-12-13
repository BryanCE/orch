// Package runtimes contains the closed runtime vocabulary.
package runtimes

// OrchRuntime is a runtime orch can use.
type OrchRuntime string

const (
	OrchRuntimeNode OrchRuntime = "node"
	OrchRuntimeDeno OrchRuntime = "deno"
	OrchRuntimeBun  OrchRuntime = "bun"
	DefaultRuntime  OrchRuntime = OrchRuntimeNode
)

// OrchRuntimes lists the supported runtimes.
var OrchRuntimes = []OrchRuntime{OrchRuntimeNode, OrchRuntimeDeno, OrchRuntimeBun}
