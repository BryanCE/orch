package verbs

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// `orch models` is what each installed harness says it can run.
//
// This is DISCOVERY, and it is why a quicklist can stay small: every model a harness offers is
// listed here whether or not it is in `models.preferred` or `models.allowed`, so a model outside
// the picker quicklist stays findable and stays launchable.

// readTargets is the harnesses to list: the one named by --harness, else every installed one in order.
func readTargets(only *string, enabled []types.AdapterId) ([]types.AdapterId, error) {
	if len(enabled) == 0 {
		return nil, commands.Die("no harnesses are installed - run: orch setup")
	}
	if only == nil {
		return append([]types.AdapterId{}, enabled...), nil
	}
	supported := make([]string, len(enabled))
	for i, id := range enabled {
		supported[i] = string(id)
	}
	chosen, err := composition.ValidateSetupFlag("harness", *only, supported)
	if err != nil {
		return nil, err
	}
	return []types.AdapterId{types.AdapterId(chosen)}, nil
}

// readCatalogues is what each targeted harness reports it can run, asked of orchd, which runs the adapters. One
// that cannot enumerate lists nothing here rather than borrowing another harness's catalogue.
func readCatalogues(ctx context.Context, services types.DaemonClient, targets []types.AdapterId) (types.CatalogueReader, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return nil, err
	}
	commandMs := settings.Timeouts.AdapterCommandMS
	answer, err := commands.ReadRpc(ctx, services, wire.HarnessCataloguesCall(wire.HarnessCataloguesParams{Harnesses: targets, Host: nil}), &commandMs)
	if err != nil {
		return nil, err
	}
	byID := make(map[types.AdapterId][]types.HarnessModel)
	for _, catalogue := range answer.Catalogues {
		if catalogue.Error != nil {
			commands.WriteStdout(fmt.Sprintf("  %v: could not list models - %s\n", catalogue.Id, *catalogue.Error))
		}
		byID[types.AdapterId(catalogue.Id)] = catalogue.Models
	}
	return func(id types.AdapterId) []types.HarnessModel { return byID[id] }, nil
}

// matchingModels keeps the rows the filters admit. No match is an empty result, never a fall back to the
// whole catalogue. `models.allowed` is deliberately not consulted: it gates launches, not sight.
func matchingModels(offered []types.HarnessModel, preferred []string, filters types.ModelFilters) []types.HarnessModel {
	var needle *string
	if filters.Search != nil {
		lowered := strings.ToLower(*filters.Search)
		needle = &lowered
	}
	kept := []types.HarnessModel{}
	for _, model := range offered {
		if filters.QuicklistOnly && !contains(preferred, model.Spec) {
			continue
		}
		if needle == nil {
			kept = append(kept, model)
			continue
		}
		if strings.Contains(strings.ToLower(model.Spec), *needle) || (model.Label != nil && strings.Contains(strings.ToLower(*model.Label), *needle)) {
			kept = append(kept, model)
		}
	}
	return kept
}

func contains(items []string, item string) bool {
	for _, candidate := range items {
		if candidate == item {
			return true
		}
	}
	return false
}

// tuningSettings is the defaults the tuning resolver reads, from the settings.
func tuningSettings(settings types.OrchSettings) policy.TuningSettingsContainer {
	models := map[string]string{}
	for id, model := range settings.Defaults.Models {
		models[string(id)] = model
	}
	byHarness := map[string]string{}
	for id, level := range settings.Defaults.ThinkingByHarness {
		byHarness[string(id)] = string(level)
	}
	return policy.TuningSettingsContainer{Defaults: policy.TuningDefaults{Models: models, Thinking: orchd.ThinkingLevel(settings.Defaults.Thinking), ThinkingByHarness: byHarness}}
}

// buildSection is one harness's section, numbered in display order so `--pick=<n>` names the row the user read.
func buildSection(id types.AdapterId, settings types.OrchSettings, filters types.ModelFilters, read types.CatalogueReader) types.HarnessSection {
	preferred := settings.Models.Preferred[id]
	configuredDefault := settings.Defaults.Models[id]
	var configured *string
	if configuredDefault != "" {
		configured = &configuredDefault
	}
	var defaultBare *string
	if tuning := policy.ResolveTuning(policy.TuningRequest{Model: configured, Harness: id, Settings: tuningSettings(settings)}); tuning != nil {
		defaultBare = &tuning.Model
	}
	shown := matchingModels(read(id), preferred, filters)
	models := make([]orchd.ModelsRowOutput, len(shown))
	for position, model := range shown {
		row := orchd.ModelsRowOutput{Index: int64(position + 1), Spec: model.Spec, Default: defaultBare != nil && model.Spec == *defaultBare, Preferred: contains(preferred, model.Spec)}
		if model.Label != nil && *model.Label != "" {
			row.Label = model.Label
		}
		models[position] = row
	}
	return types.HarnessSection{ID: id, Default: configured, Preferred: append([]string{}, preferred...), Models: models}
}

// BuildSections is every targeted harness's catalogue, in configured order.
func BuildSections(targets []types.AdapterId, settings types.OrchSettings, filters types.ModelFilters, read types.CatalogueReader) []types.HarnessSection {
	sections := make([]types.HarnessSection, len(targets))
	for i, id := range targets {
		sections[i] = buildSection(id, settings, filters, read)
	}
	return sections
}

// rowMarks is how a row is marked: what the harness launches on, what its own picker cycles.
func rowMarks(row orchd.ModelsRowOutput) string {
	marks := []string{}
	if row.Default {
		marks = append(marks, "default")
	}
	if row.Preferred {
		marks = append(marks, "picker")
	}
	return strings.Join(marks, ",")
}

// RenderSections is the human-readable listing: one titled table per harness.
func RenderSections(sections []types.HarnessSection) string {
	parts := make([]string, len(sections))
	for i, section := range sections {
		defaultText := "(none)"
		if section.Default != nil {
			defaultText = *section.Default
		}
		picker := "none"
		if len(section.Preferred) > 0 {
			picker = strconv.Itoa(len(section.Preferred))
		}
		title := fmt.Sprintf("%v  (default %s, picker %s)", section.ID, defaultText, picker)
		if len(section.Models) == 0 {
			parts[i] = title + "\n  no models listed\n"
			continue
		}
		rows := make([][]string, len(section.Models))
		for j, row := range section.Models {
			label := ""
			if row.Label != nil {
				label = *row.Label
			}
			rows[j] = []string{strconv.FormatInt(row.Index, 10), row.Spec, label, rowMarks(row)}
		}
		parts[i] = title + "\n" + text.RenderTable([]string{"#", "MODEL", "LABEL", "MARKS"}, rows, []int{4, 48, 40, 14}) + "\n"
	}
	return strings.Join(parts, "\n")
}

// PickedSpec is the one spec a `--pick` names; it returns an error naming why it named none. A numeric pick reads the
// displayed index, so it needs exactly one harness section to be unambiguous.
func PickedSpec(sections []types.HarnessSection, pick string) (string, error) {
	wanted, numeric := commands.JsNumber(pick)
	if numeric && !math.IsInf(wanted, 0) && math.Trunc(wanted) == wanted {
		if len(sections) != 1 {
			return "", fmt.Errorf("--pick=%s is ambiguous across %d harnesses - name one with --harness <harness>", pick, len(sections))
		}
		section := sections[0]
		for _, candidate := range section.Models {
			if float64(candidate.Index) == wanted {
				return candidate.Spec, nil
			}
		}
		return "", fmt.Errorf("--pick=%s is out of range - %v listed %d model(s)", pick, section.ID, len(section.Models))
	}
	matches := []types.HarnessSection{}
	for _, section := range sections {
		for _, row := range section.Models {
			if row.Spec == pick {
				matches = append(matches, section)
				break
			}
		}
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("--pick=%s matched no listed model", pick)
	}
	if len(matches) > 1 {
		ids := make([]string, len(matches))
		for i, section := range matches {
			ids[i] = string(section.ID)
		}
		return "", fmt.Errorf("--pick=%s is offered by %s - name one with --harness <harness>", pick, strings.Join(ids, ", "))
	}
	return pick, nil
}

// writePickedSpec prints the one spec `--pick` resolves to, so another command can consume it verbatim.
func writePickedSpec(sections []types.HarnessSection, pick string) error {
	spec, err := PickedSpec(sections, pick)
	if err != nil {
		return commands.Die(util.ErrorMessage(err))
	}
	commands.WriteStdout(spec + "\n")
	return nil
}

// CmdModels lists what each installed harness can run. It reads adapters only and writes nothing: neither
// `--pick` nor a filter ever changes a recorded default, quicklist, or allowlist.
func CmdModels(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("models", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) > 0 {
		noun := "arguments"
		if len(positional) == 1 {
			noun = "argument"
		}
		reason := fmt.Sprintf("orch models: unknown %s %s", noun, strings.Join(positional, " "))
		return cli.UsageErrorFor(invocation.Command, invocation.Path, &reason)
	}
	asJSON := flags.Has("--json")
	pick := flags.Value("--pick")
	if pick != nil && asJSON {
		return commands.Die("--pick prints one model spec and --json prints the catalogue; pass one or the other")
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return commands.Die(util.ErrorMessage(err))
	}
	search := flags.Value("--search")
	targets, err := readTargets(flags.Value("--harness"), settings.Enabled.Adapters)
	if err != nil {
		return err
	}
	read, err := readCatalogues(ctx, commands.DaemonClientOf(services), targets)
	if err != nil {
		return err
	}
	sections := BuildSections(targets, settings, types.ModelFilters{QuicklistOnly: flags.Has("--preferred"), Search: search}, read)
	if pick != nil {
		return writePickedSpec(sections, *pick)
	}
	if asJSON {
		harnesses := make([]orchd.ModelsHarnessOutput, len(sections))
		for sectionIndex, section := range sections {
			rows := make([]orchd.ModelsRowOutput, len(section.Models))
			for rowIndex, row := range section.Models {
				rows[rowIndex] = orchd.ModelsRowOutput{
					Index:     row.Index,
					Spec:      row.Spec,
					Label:     row.Label,
					Default:   row.Default,
					Preferred: row.Preferred,
				}
			}
			harnesses[sectionIndex] = orchd.ModelsHarnessOutput{
				Id:        orchd.AdapterId(section.ID),
				Default:   section.Default,
				Preferred: section.Preferred,
				Models:    rows,
			}
		}
		output := orchd.ModelsOutput{Harnesses: harnesses}
		commands.WriteStdout(orchjson.Text(output, true) + "\n")
		return nil
	}
	commands.WriteStdout(RenderSections(sections))
	return nil
}
