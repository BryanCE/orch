package policy_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestThinkingLevelConstantsMatch(t *testing.T) {
	for _, level := range []orchd.ThinkingLevel{
		orchd.ThinkingLevelOff,
		orchd.ThinkingLevelMinimal,
		orchd.ThinkingLevelLow,
		orchd.ThinkingLevelMedium,
		orchd.ThinkingLevelHigh,
		orchd.ThinkingLevelXhigh,
		orchd.ThinkingLevelMax,
	} {
		if !policy.IsThinkingLevel(string(level)) {
			t.Errorf("expected %q to be a thinking level", level)
		}
	}
}
