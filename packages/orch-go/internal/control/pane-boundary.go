package control

// paneBoundaryPlan is the answer for whether a pane verb can run on its target. Role is the role the
// verb drives, set when Outcome is "invoke".
type paneBoundaryPlan[Role any] struct {
	Outcome string `json:"outcome"`
	Role    *Role  `json:"role,omitempty"`
	Text    string `json:"text,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// PaneBoundary decides whether a pane verb applies to an agent and its environment role. A nil role
// is an environment that does not provide the verb.
func PaneBoundary[Role any](target, command string, role *Role, hasPane bool) paneBoundaryPlan[Role] {
	if !hasPane {
		return paneBoundaryPlan[Role]{Outcome: "answer", Reason: "no-pane", Text: target + " has no pane; " + command + " does not apply."}
	}
	if role == nil {
		return paneBoundaryPlan[Role]{Outcome: "answer", Reason: "no-environment-role", Text: "this pane environment does not provide " + command}
	}
	return paneBoundaryPlan[Role]{Outcome: "invoke", Role: role}
}
