package commands_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestTargetNamePrefersTheAgentRow(t *testing.T) {
	var resolved commands.ResolvedTarget
	if err := json.Unmarshal([]byte(`{"entity":{"key":"k1","name":"entity"},"view":{"name":"row"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := commands.TargetName(resolved); got != "row" {
		t.Fatalf("TargetName = %q", got)
	}
	if err := json.Unmarshal([]byte(`{"entity":{"key":"k1","name":null},"view":null}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := commands.TargetName(resolved); got != "k1" {
		t.Fatalf("TargetName = %q", got)
	}
}

func TestLifecycleTargetName(t *testing.T) {
	var resolved commands.ResolvedLifecycle
	if err := json.Unmarshal([]byte(`{"key":"k2","entity":{"key":"k2","name":"entity"},"view":null}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := commands.LifecycleTargetName(resolved); got != "entity" {
		t.Fatalf("LifecycleTargetName = %q", got)
	}
}

func TestPlaceLabel(t *testing.T) {
	var resolved commands.ResolvedLifecycle
	if err := json.Unmarshal([]byte(`{"key":"k3","place":{"kind":"here","handle":"%7"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := commands.PlaceLabel(resolved); got != "%7" {
		t.Fatalf("PlaceLabel = %q", got)
	}
	if err := json.Unmarshal([]byte(`{"key":"k3","place":{"kind":"remote"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := commands.PlaceLabel(resolved); got != "k3" {
		t.Fatalf("PlaceLabel = %q", got)
	}
}

func TestRefuseForeignHolder(t *testing.T) {
	holder := "other"
	err := commands.RefuseForeignHolder(commands.CallerSelf{}, "ctx", orchd.Some(holder), false, false)
	want := `Target "ctx" is owned by other. Use --steal to override.`
	if err == nil || err.Error() != want {
		t.Fatalf("RefuseForeignHolder = %v, want %q", err, want)
	}
	if err := commands.RefuseForeignHolder(commands.CallerSelf{}, "ctx", orchd.Some(holder), true, false); err != nil {
		t.Fatalf("an owner is refused: %v", err)
	}
	if err := commands.RefuseForeignHolder(commands.CallerSelf{}, "ctx", orchd.Optional[string]{}, false, false); err != nil {
		t.Fatalf("an unheld target is refused: %v", err)
	}
}
