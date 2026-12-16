package shell_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/schema"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func repairDefects() []types.SettingsDefect {
	suggestion := "fleet.max_depth"
	return []types.SettingsDefect{
		{Path: "fleet.max_depht", Value: &schema.Value{Kind: schema.Number, Num: 3}, Problem: "not a settings key", Suggestion: orchd.Some(suggestion)},
		{Path: "fleet.max_agents_per_tab", Value: &schema.Value{Kind: schema.String, Str: "many"}, Problem: "expected number", Expected: []byte("4")},
	}
}

func TestRepairOnceReturnsTheChoicesMade(t *testing.T) {
	terminal := scripted(typed("r"), named("down"), typed("S"), named("return"))
	chosen, err := shell.XRepairOnce(context.Background(), terminal, settings.CreateRepairState(repairDefects()), "/orch/settings.json", orchd.Optional[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if chosen == nil {
		t.Fatal("the pass was cancelled")
	}
	if chosen.Choices[0] != types.RepairChoiceRename || chosen.Choices[1] != types.RepairChoiceSet {
		t.Fatalf("choices = %v", chosen.Choices)
	}
	if !strings.Contains(terminal.out.String(), "/orch/settings.json") || !strings.Contains(terminal.out.String(), "repair") {
		t.Fatalf("the repair screen never drew the file: %q", terminal.out.String())
	}
}

func TestRepairOnceIgnoresOtherKeysAndLeavesOnEscape(t *testing.T) {
	terminal := scripted(typed("q"), named("tab"), typed("l"), named("return"))
	chosen, err := shell.XRepairOnce(context.Background(), terminal, settings.CreateRepairState(repairDefects()), "/orch/settings.json", orchd.Optional[string]{})
	if err != nil || chosen == nil {
		t.Fatalf("chosen %v, err %v", chosen, err)
	}
	if chosen.Choices[0] != types.RepairChoiceLeave {
		t.Fatalf("choices = %v", chosen.Choices)
	}
	terminal = scripted(typed("r"), named("escape"))
	left, err := shell.XRepairOnce(context.Background(), terminal, settings.CreateRepairState(repairDefects()), "/orch/settings.json", orchd.Optional[string]{})
	if err != nil || left != nil {
		t.Fatalf("left = %v, err %v", left, err)
	}
}

func TestRepairOnceShowsTheStatusUntilAKeyIsPressed(t *testing.T) {
	status := orchd.Some("applied 1 repair")
	terminal := scripted(typed("l"), named("return"))
	if _, err := shell.XRepairOnce(context.Background(), terminal, settings.CreateRepairState(repairDefects()), "/orch/settings.json", status); err != nil {
		t.Fatal(err)
	}
	first := terminal.out.String()
	if !strings.Contains(first, "applied 1 repair") {
		t.Fatalf("the status was never shown: %q", first)
	}
}

func TestRepairSettingsFileNeedsNothingForAFileTheSchemaAccepts(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager(`{"schemaVersion":1,"runtime":"node"}`)}
	ok, err := shell.XRepairSettingsFile(context.Background(), layers, nil)
	if err != nil || !ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}
	absent := shell.SettingsLayers{Registry: reg, Global: &stubManager{file: "/orch/settings.json", scope: types.GlobalSettingsScope{}}}
	if ok, err := shell.XRepairSettingsFile(context.Background(), absent, nil); err != nil || !ok {
		t.Fatalf("an absent file: ok %v, err %v", ok, err)
	}
}

func TestRepairSettingsFileLeavesTheFileWhenThePersonQuits(t *testing.T) {
	saved := &savedWrites{}
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager("{not json"), Save: saved.save}
	terminal := scripted(named("escape"))
	ok, err := shell.XRepairSettingsFile(context.Background(), layers, terminal)
	if err != nil || ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}
	if saved.count != 0 {
		t.Fatalf("saved %d times without a choice", saved.count)
	}
}

func TestRepairSettingsFileAsksAgainWhenNothingIsChosen(t *testing.T) {
	saved := &savedWrites{}
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager("{not json"), Save: saved.save}
	terminal := scripted(named("return"), named("escape"))
	ok, err := shell.XRepairSettingsFile(context.Background(), layers, terminal)
	if err != nil || ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}
	if saved.count != 0 {
		t.Fatalf("saved %d times with nothing chosen", saved.count)
	}
	if !strings.Contains(terminal.out.String(), "nothing chosen yet - r/s/d picks a fix for the focused key, esc leaves the file untouched") {
		t.Fatalf("the second pass never said nothing was chosen: %q", terminal.out.String())
	}
}

func TestRepairSettingsFileNeedsATerminal(t *testing.T) {
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	layers := shell.SettingsLayers{Registry: reg, Global: globalManager("{not json")}
	if _, err := shell.XRepairSettingsFile(context.Background(), layers, nil); !errors.Is(err, tui.ErrNoTerminal) {
		t.Fatalf("error = %v", err)
	}
}
