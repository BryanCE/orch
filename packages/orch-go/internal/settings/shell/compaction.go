package shell

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const harnessDefault = "harness default"

// tokensKind is what a compaction point is: a whole number of tokens, at least 1.
var tokensKind = func() types.SettingKind {
	whole := true
	minimum := 1.0
	return types.SettingKind{Kind: types.SettingKindNumber, Whole: &whole, Min: &minimum}
}()

// cancelWith closes the edit with the value unchanged and says why.
func cancelWith(session *Session, editing types.EditingState, status string) {
	CancelEdit(session, editing, &status)
}

// tokenText prints a token count the way JavaScript prints a number.
func tokenText(tokens float64) string {
	return strconv.FormatFloat(tokens, 'f', -1, 64)
}

// withPair is the table with one pair set, or dropped when tokens is nil so the harness default wins.
func withPair(table types.CompactionTable, harness types.AdapterId, model string, tokens *float64) types.CompactionTable {
	models := map[string]float64{}
	for name, value := range table[string(harness)] {
		if name != model {
			models[name] = value
		}
	}
	if tokens != nil {
		models[model] = *tokens
	}
	result := types.CompactionTable{}
	for name, entries := range table {
		if name != string(harness) && len(entries) > 0 {
			result[name] = entries
		}
	}
	if len(models) > 0 {
		result[string(harness)] = models
	}
	return result
}

// concreteModelSet is each concrete model a harness runs, in the order they were listed, with the
// aliases that run it now.
type concreteModelSet struct {
	order   []string
	aliases map[string][]string
}

// concreteModels is each concrete model the harness runs, with the aliases that run it now.
func concreteModels(ctx context.Context, harness types.AdapterId, offers composition.HarnessOffers) (concreteModelSet, error) {
	models := concreteModelSet{order: []string{}, aliases: map[string][]string{}}
	offer, err := composition.ReadHarnessCatalogue(ctx, harness, offers, false)
	if err != nil {
		return models, err
	}
	for _, model := range offer.Models {
		concrete := policy.ConcreteModel(model)
		aliases, listed := models.aliases[concrete]
		if !listed {
			models.order = append(models.order, concrete)
			aliases = []string{}
		}
		if model.Spec != concrete {
			aliases = append(aliases, model.Spec)
		}
		models.aliases[concrete] = aliases
	}
	return models, nil
}

// modelNote is what a model row shows: its aliases and its point, or why a recorded key does nothing.
func modelNote(aliases []string, listed bool, tokens *float64) string {
	point := harnessDefault
	if tokens != nil {
		point = tokenText(*tokens)
	}
	if !listed {
		return point + " · not a model the harness runs; unused"
	}
	named := ""
	if len(aliases) > 0 {
		named = strings.Join(aliases, ", ") + " · "
	}
	return named + point
}

// tokensRefusal is why input is not a count: empty clears the pair; anything else is a positive token count.
func tokensRefusal(input string) *string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil
	}
	parsed := settings.ParseNumberSetting(tokensKind, trimmed)
	if parsed.Ok {
		return nil
	}
	reason := parsed.Reason
	return &reason
}

// pickHarness is the enabled harness to edit: asked only when more than one takes a compaction point.
func pickHarness(ctx context.Context, session *Session, harnesses []types.AdapterId) (*types.AdapterId, error) {
	var picked *string
	if len(harnesses) == 1 {
		only := string(harnesses[0])
		picked = &only
	} else {
		choices := make([]string, len(harnesses))
		for i, harness := range harnesses {
			choices[i] = string(harness)
		}
		answer, err := AskChoice(ctx, session, choices, nil, nil)
		if err != nil {
			return nil, err
		}
		picked = answer
	}
	if picked == nil {
		return nil, nil
	}
	for _, candidate := range harnesses {
		if string(candidate) == *picked {
			found := candidate
			return &found, nil
		}
	}
	return nil, nil
}

// pickModel is one concrete model, then any recorded key the harness does not run, so that one can be cleared.
func pickModel(ctx context.Context, session *Session, models concreteModelSet, recorded map[string]float64) (*string, error) {
	choices := []string{}
	seen := map[string]bool{}
	for _, model := range models.order {
		if !seen[model] {
			seen[model] = true
			choices = append(choices, model)
		}
	}
	recordedModels := make([]string, 0, len(recorded))
	for model := range recorded {
		recordedModels = append(recordedModels, model)
	}
	sort.Strings(recordedModels)
	for _, model := range recordedModels {
		if !seen[model] {
			seen[model] = true
			choices = append(choices, model)
		}
	}
	notes := make(map[string]string, len(choices))
	for _, model := range choices {
		aliases, listed := models.aliases[model]
		var tokens *float64
		if value, held := recorded[model]; held {
			tokens = &value
		}
		notes[model] = modelNote(aliases, listed, tokens)
	}
	return AskChoice(ctx, session, choices, nil, notes)
}

// EditCompaction picks a harness that takes a compaction point, one of its models, then the token
// count. An empty count drops the pair, so that model launches on the harness's own default.
func EditCompaction(ctx context.Context, session *Session, offers composition.HarnessOffers, editing types.EditingState) error {
	current, err := EditTarget(session).Current()
	if err != nil {
		return err
	}
	table := current.Workers.CompactAtTokens
	enabled := current.Enabled.Adapters
	listed, err := offers(ctx, enabled)
	if err != nil {
		return err
	}
	harnesses := []types.AdapterId{}
	for _, offer := range listed {
		if offer.Compaction {
			harnesses = append(harnesses, offer.Id)
		}
	}
	if len(harnesses) == 0 {
		cancelWith(session, editing, "no enabled harness takes a compaction point")
		return nil
	}
	id, err := pickHarness(ctx, session, harnesses)
	if err != nil {
		return err
	}
	if id == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	recorded := table[string(*id)]
	models, err := concreteModels(ctx, *id, offers)
	if err != nil {
		return err
	}
	if len(models.order) == 0 {
		cancelWith(session, editing, fmt.Sprintf("%s lists no models", *id))
		return nil
	}
	model, err := pickModel(ctx, session, models, recorded)
	if err != nil {
		return err
	}
	if model == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	initial := ""
	if value, held := recorded[*model]; held {
		initial = tokenText(value)
	}
	typed, err := AskValue(ctx, session, fmt.Sprintf("%s %s compacts at (tokens, empty for %s)", *id, *model, harnessDefault), initial, nil, tokensRefusal)
	if err != nil {
		return err
	}
	if typed == nil {
		CancelEdit(session, editing, nil)
		return nil
	}
	var tokens *float64
	if trimmed := strings.TrimSpace(*typed); trimmed != "" {
		number, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return err
		}
		tokens = &number
	}
	pairs := map[string]any{}
	for harness, entries := range withPair(table, *id, *model, tokens) {
		held := make(map[string]any, len(entries))
		for name, value := range entries {
			held[name] = value
		}
		pairs[harness] = held
	}
	return CommitAndFlush(ctx, session, editing, pairs)
}
