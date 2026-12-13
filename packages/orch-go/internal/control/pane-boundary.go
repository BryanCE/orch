package control

// PaneBoundaryPlan is the answer for whether a pane verb can run on its target.
type PaneBoundaryPlan struct {
	Outcome string `json:"outcome"`
	Role    any    `json:"role,omitempty"`
	Text    string `json:"text,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// PaneBoundary decides whether a pane verb applies to an agent and its environment role.
func PaneBoundary(target, command string, role any, hasPane bool) PaneBoundaryPlan {
	if !hasPane {
		return PaneBoundaryPlan{Outcome: "answer", Reason: "no-pane", Text: target + " has no pane; " + command + " does not apply."}
	}
	if role == nil {
		return PaneBoundaryPlan{Outcome: "answer", Reason: "no-environment-role", Text: "this pane environment does not provide " + command}
	}
	return PaneBoundaryPlan{Outcome: "invoke", Role: role}
}
