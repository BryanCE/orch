package handlers

import "testing"

func TestReportedStateOfAnAgentThatReportedNothing(t *testing.T) {
	ctx, state := leaseTestState(t)
	got, err := reportedState(ctx, state, "agent-a")
	if err != nil || got != nil {
		t.Fatalf("reportedState = %v, %v", got, err)
	}
}
