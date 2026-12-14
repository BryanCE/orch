// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file.
package types

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// AgentId is an agent's minted, opaque identity.
type AgentId string

// HereAgent is an agent orchd runs on its own host.
type HereAgent struct {
	ID   AgentId      `json:"id"`
	Host orchd.HostId `json:"host"`
}

// AgentPlace is where an agent runs, from this orchd.
type AgentPlace interface{ Kind() agentPlaceKind }

// agentPlaceKind identifies an agent's place.
type agentPlaceKind string

const (
	AgentPlaceKindHere        agentPlaceKind = "here"
	AgentPlaceKindLinked      agentPlaceKind = "linked"
	AgentPlaceKindUnreachable agentPlaceKind = "unreachable"
)

// HereAgentPlace is an agent on this orchd's host.
type HereAgentPlace struct {
	Agent HereAgent `json:"agent"`
}

// Kind identifies the place as here.
func (HereAgentPlace) Kind() agentPlaceKind { return AgentPlaceKindHere }

// LinkedAgentPlace is an agent on a linked host.
type LinkedAgentPlace struct {
	Agent AgentId    `json:"agent"`
	Host  LinkedHost `json:"host"`
}

// Kind identifies the place as linked.
func (LinkedAgentPlace) Kind() agentPlaceKind { return AgentPlaceKindLinked }

// UnreachableAgentPlace is an agent on a host this orchd cannot reach.
type UnreachableAgentPlace struct {
	Agent AgentId      `json:"agent"`
	Host  orchd.HostId `json:"host"`
}

// Kind identifies the place as unreachable.
func (UnreachableAgentPlace) Kind() agentPlaceKind { return AgentPlaceKindUnreachable }

// AgentLocation is an agent's open agent_hosts row.
type AgentLocation struct {
	Host  orchd.HostId `json:"host"`
	Cwd   string       `json:"cwd"`
	Since int64        `json:"since"`
}
