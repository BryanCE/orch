// Package types holds types imported from another TypeScript directory.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// AgentLink is one live link orchd can push a delivery down to an agent.
type AgentLink interface {
	Takes() []BridgeAction
	Push(delivery orchd.BridgeDelivery)
	Abort() func()
	Reset() func() error
	Close()
}
