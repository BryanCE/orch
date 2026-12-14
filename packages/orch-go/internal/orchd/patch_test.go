package orchd

import (
	"encoding/json"
	"testing"
)

// patchFixture is a struct with one Patch field, tagged as the generator writes an optional nullable field.
type patchFixture struct {
	X Patch[string] `json:"x,omitzero"`
}

func TestPatchDecodesLeftOutNullAndSet(t *testing.T) {
	var kept patchFixture
	if err := json.Unmarshal([]byte(`{}`), &kept); err != nil {
		t.Fatal(err)
	}
	if !kept.X.IsZero() {
		t.Errorf("a left out key is not kept: %+v", kept.X)
	}

	var reset patchFixture
	if err := json.Unmarshal([]byte(`{"x":null}`), &reset); err != nil {
		t.Fatal(err)
	}
	if !reset.X.IsReset() {
		t.Errorf("a null key is not reset")
	}

	var set patchFixture
	if err := json.Unmarshal([]byte(`{"x":"a"}`), &set); err != nil {
		t.Fatal(err)
	}
	if value, ok := set.X.Value(); !ok || value != "a" {
		t.Errorf("a string key is not set to a: %q, %t", value, ok)
	}
}

func TestPatchEncodesLeftOutNullAndSet(t *testing.T) {
	cases := []struct {
		name  string
		patch Patch[string]
		want  string
	}{
		{"kept", PatchKeep[string](), `{}`},
		{"reset", PatchReset[string](), `{"x":null}`},
		{"set", PatchSet("a"), `{"x":"a"}`},
	}
	for _, c := range cases {
		got, err := json.Marshal(patchFixture{X: c.patch})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if string(got) != c.want {
			t.Errorf("%s encodes as %s, want %s", c.name, got, c.want)
		}
	}
}

func TestPatchApplyEachState(t *testing.T) {
	previous := "old"

	if got := PatchKeep[string]().Apply(&previous); got != &previous {
		t.Errorf("a kept field does not keep its previous value")
	}
	if got := PatchReset[string]().Apply(&previous); got != nil {
		t.Errorf("a reset field is %v, want nil", *got)
	}
	got := PatchSet("new").Apply(&previous)
	if got == nil || *got != "new" {
		t.Fatalf("a set field is %v, want new", got)
	}
	if got == &previous {
		t.Errorf("a set field points at the previous value, not at a copy")
	}
}

func TestPatchSetOrKeepFromAPointer(t *testing.T) {
	if !PatchSetOrKeep[string](nil).IsZero() {
		t.Errorf("a nil pointer does not keep the field")
	}
	value := "a"
	if got, ok := PatchSetOrKeep(&value).Value(); !ok || got != "a" {
		t.Errorf("a pointer to a does not set the field to a: %q, %t", got, ok)
	}
}

func TestPatchValueIsZeroUnlessSet(t *testing.T) {
	if value, ok := PatchReset[string]().Value(); ok || value != "" {
		t.Errorf("a reset field has a value: %q, %t", value, ok)
	}
	if value, ok := PatchKeep[string]().Value(); ok || value != "" {
		t.Errorf("a kept field has a value: %q, %t", value, ok)
	}
}
