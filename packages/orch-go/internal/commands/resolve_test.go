package commands

import (
	"encoding/json"
	"testing"
)

func TestDisplayName(t *testing.T) {
	name := "ctx"
	if got := DisplayName(&name, "key-1"); got != "ctx" {
		t.Fatalf("DisplayName = %q", got)
	}
	if got := DisplayName(nil, "key-1"); got != "key-1" {
		t.Fatalf("DisplayName = %q", got)
	}
}

func TestTargetNamePrefersTheAgentRow(t *testing.T) {
	var resolved ResolvedTarget
	if err := json.Unmarshal([]byte(`{"entity":{"key":"k1","name":"entity"},"view":{"name":"row"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := TargetName(resolved); got != "row" {
		t.Fatalf("TargetName = %q", got)
	}
	if err := json.Unmarshal([]byte(`{"entity":{"key":"k1","name":null},"view":null}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := TargetName(resolved); got != "k1" {
		t.Fatalf("TargetName = %q", got)
	}
}

func TestLifecycleTargetName(t *testing.T) {
	var resolved ResolvedLifecycle
	if err := json.Unmarshal([]byte(`{"key":"k2","entity":{"key":"k2","name":"entity"},"view":null}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := LifecycleTargetName(resolved); got != "entity" {
		t.Fatalf("LifecycleTargetName = %q", got)
	}
}

func TestPlaceLabel(t *testing.T) {
	var resolved ResolvedLifecycle
	if err := json.Unmarshal([]byte(`{"key":"k3","place":{"kind":"here","handle":"%7"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := PlaceLabel(resolved); got != "%7" {
		t.Fatalf("PlaceLabel = %q", got)
	}
	if err := json.Unmarshal([]byte(`{"key":"k3","place":{"kind":"remote"}}`), &resolved); err != nil {
		t.Fatal(err)
	}
	if got := PlaceLabel(resolved); got != "k3" {
		t.Fatalf("PlaceLabel = %q", got)
	}
}

func TestRefuseForeignHolder(t *testing.T) {
	holder := "other"
	err := RefuseForeignHolder(CallerSelf{}, "ctx", &holder, false, false)
	want := `Target "ctx" is owned by other. Use --steal to override.`
	if err == nil || err.Error() != want {
		t.Fatalf("RefuseForeignHolder = %v, want %q", err, want)
	}
	if err := RefuseForeignHolder(CallerSelf{}, "ctx", &holder, true, false); err != nil {
		t.Fatalf("an owner is refused: %v", err)
	}
	if err := RefuseForeignHolder(CallerSelf{}, "ctx", nil, false, false); err != nil {
		t.Fatalf("an unheld target is refused: %v", err)
	}
}
