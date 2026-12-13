package policy

// AgentScopeInput is the ownership information used to scope an agent.
type AgentScopeInput struct {
	SpaceWide       bool    `json:"spaceWide"`
	MineAddress     *string `json:"mineAddress"`
	LeaseOwner      *string `json:"leaseOwner"`
	RecordSpawnedBy *string `json:"recordSpawnedBy,omitempty"`
}

// AgentInMineScope reports whether the agent belongs to the caller.
func AgentInMineScope(input AgentScopeInput) bool {
	if input.MineAddress == nil || *input.MineAddress == "" {
		return false
	}
	if input.LeaseOwner != nil && *input.LeaseOwner != *input.MineAddress {
		return false
	}
	return input.LeaseOwner != nil && *input.LeaseOwner == *input.MineAddress || input.RecordSpawnedBy != nil && *input.RecordSpawnedBy == *input.MineAddress
}

// AgentInScope reports whether the agent belongs to the requested scope.
func AgentInScope(input AgentScopeInput) bool { return input.SpaceWide || AgentInMineScope(input) }

// CallerScopeChoice is a caller's scope flag or its absence.
type CallerScopeChoice string

const (
	CallerScopeAuto CallerScopeChoice = "auto"
	CallerScopeMine CallerScopeChoice = "mine"
	CallerScopeAny  CallerScopeChoice = "any"
)

// ResolvedCallerScope is the ownership filter applied to a listing.
type ResolvedCallerScope struct {
	Mine    bool    `json:"mine"`
	Address *string `json:"address,omitempty"`
}

// ResolveCallerScopeOf turns the caller's flag into the filter the listing applies.
func ResolveCallerScopeOf(choice CallerScopeChoice, self struct {
	ID *string `json:"id"`
}) ResolvedCallerScope {
	if choice == CallerScopeAny {
		return ResolvedCallerScope{Mine: false}
	}
	address := self.ID
	if choice == CallerScopeMine {
		return ResolvedCallerScope{Mine: true, Address: address}
	}
	return ResolvedCallerScope{Mine: address != nil, Address: address}
}
