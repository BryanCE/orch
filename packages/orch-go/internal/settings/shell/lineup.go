package shell

import (
	"context"
	"io"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EditLineup picks the council's members harness by harness, from the models each one lists and may launch, so the row never takes a model models.allowed would refuse.
func EditLineup(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	if err := writeLineupScreen(os.Stdout); err != nil {
		return err
	}
	current, err := EditTarget(session).Current()
	if err != nil {
		return err
	}
	picked, err := composition.ResolveCouncilModels(ctx, current, offers, current.Enabled.Adapters, councilPickers(session))
	if err != nil {
		return err
	}
	if picked == nil {
		return CommitPick(ctx, session, editing, nil)
	}
	lineup := make(map[string]any, len(picked))
	for harness, members := range picked {
		names := make([]any, len(members))
		for i, member := range members {
			names[i] = member
		}
		lineup[string(harness)] = names
	}
	return CommitPick(ctx, session, editing, lineup)
}

// thinkingLevels are the levels a council member can run at.
var thinkingLevels = []types.ThinkingLevel{
	types.ThinkingLevelOff, types.ThinkingLevelMinimal, types.ThinkingLevelLow, types.ThinkingLevelMedium,
	types.ThinkingLevelHigh, types.ThinkingLevelXhigh, types.ThinkingLevelMax,
}

// councilPickers asks the council's two questions on this editor's screen: which models sit, and the
// thinking level each one runs at.
func councilPickers(session *Session) composition.CouncilPickers {
	return composition.CouncilPickers{
		Models: func(ctx context.Context, _ types.AdapterId, launchable []orchd.HarnessModel, recorded []string) ([]string, error) {
			return AskMulti(ctx, session, modelSpecs(launchable), recorded)
		},
		Thinking: func(ctx context.Context, _ types.AdapterId, _ string, initial string) (*string, error) {
			levels := make([]string, len(thinkingLevels))
			for i, level := range thinkingLevels {
				levels[i] = string(level)
			}
			return AskChoice(ctx, session, levels, &initial, nil)
		},
	}
}

func writeLineupScreen(out io.Writer) error {
	_, err := io.WriteString(out, tui.ClearScreen)
	return err
}
