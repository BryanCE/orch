package council

import (
	"fmt"
	"sort"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CouncilStop is the stop rule the council settings name.
type CouncilStopResult struct {
	Stop        string  `json:"stop"`
	Rounds      int     `json:"rounds,omitempty"`
	TargetScore float64 `json:"targetScore,omitempty"`
	Patience    int     `json:"patience,omitempty"`
}

// ReviewScore is a review's nullable score.
type ReviewScore struct {
	Score orchd.Optional[float64] `json:"score"`
}

// CouncilRoundScore is a round's nullable score.
type CouncilRoundScore struct {
	Round int                     `json:"round"`
	Score orchd.Optional[float64] `json:"score"`
}

// roundMeanRecord is a round and its mean.
type roundMeanRecord struct {
	Round int     `json:"round"`
	Mean  float64 `json:"mean"`
}

// CouncilSettings holds the council settings used to choose a stop rule.
type CouncilSettings struct {
	Stop        string  `json:"stop"`
	Rounds      int     `json:"rounds"`
	TargetScore float64 `json:"target_score"`
	Patience    int     `json:"patience"`
}

// CouncilStopFromSettings returns the stop rule the council settings name.
func CouncilStop(input CouncilSettings) CouncilStopResult {
	if input.Stop == "rounds" {
		return CouncilStopResult{Stop: "rounds", Rounds: input.Rounds}
	}
	return CouncilStopResult{Stop: "score", TargetScore: input.TargetScore, Patience: input.Patience}
}

// RoundMeanOf returns the mean of a round's scores, counting only members that scored it; nil when none did.
func RoundMean(reviews []ReviewScore) *float64 {
	total, count := 0.0, 0
	for _, review := range reviews {
		if review.Score.Set {
			total += review.Score.Value
			count++
		}
	}
	if count == 0 {
		return nil
	}
	mean := total / float64(count)
	return &mean
}

// RoundMeans returns each scored round's mean in round order.
func RoundMeans(reviews []CouncilRoundScore) []roundMeanRecord {
	groups := map[int][]ReviewScore{}
	for _, review := range reviews {
		groups[review.Round] = append(groups[review.Round], ReviewScore{Score: review.Score})
	}
	rounds := make([]int, 0, len(groups))
	for round := range groups {
		rounds = append(rounds, round)
	}
	sort.Ints(rounds)
	means := make([]roundMeanRecord, 0, len(rounds))
	for _, round := range rounds {
		if mean := RoundMean(groups[round]); mean != nil {
			means = append(means, roundMeanRecord{Round: round, Mean: *mean})
		}
	}
	return means
}

func flatStreak(means []roundMeanRecord) []roundMeanRecord {
	start := len(means) - 1
	for start > 0 {
		if means[start].Mean > means[start-1].Mean {
			break
		}
		start--
	}
	return means[start:]
}

// StopReason says why a council takes no next round, or nil while it goes on.
func StopReason(stop CouncilStopResult, run int, means []roundMeanRecord) orchd.Optional[string] {
	if stop.Stop == "rounds" {
		if run >= stop.Rounds {
			message := fmt.Sprintf("has run its %d rounds. Close it, or raise council.rounds to go on", stop.Rounds)
			return orchd.Some(message)
		}
		return orchd.Optional[string]{}
	}
	if len(means) == 0 {
		return orchd.Optional[string]{}
	}
	last := means[len(means)-1]
	if last.Mean >= stop.TargetScore {
		message := fmt.Sprintf("reached %.1f, at or above council.target_score %s. Close it, or raise council.target_score to go on", last.Mean, js.Number(stop.TargetScore))
		return orchd.Some(message)
	}
	streak := flatStreak(means)
	if len(streak) <= stop.Patience+1 {
		return orchd.Optional[string]{}
	}
	since := streak[0]
	scores := ""
	for i, item := range streak {
		if i > 0 {
			scores += ", "
		}
		scores += fmt.Sprintf("%.1f", item.Mean)
	}
	message := fmt.Sprintf("stalled: its mean has not risen since round %d (%s); raise council.patience or change the subject", since.Round, scores)
	return orchd.Some(message)
}

// StopRule explains how a council stops, as words.
func StopRule(stop CouncilStopResult) string {
	if stop.Stop == "rounds" {
		return fmt.Sprintf("after %d rounds", stop.Rounds)
	}
	return fmt.Sprintf("at a mean of %s, or after %d rounds in a row without a rise", js.Number(stop.TargetScore), stop.Patience+1)
}
