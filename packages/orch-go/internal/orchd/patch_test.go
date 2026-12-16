package orchd_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"
)

// patchFixture is a struct with one Patch field, tagged as the generator writes an optional nullable field.
type patchFixture struct {
	X orchd.Patch[string] `json:"x,omitzero"`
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
		patch orchd.Patch[string]
		want  string
	}{
		{"kept", orchd.PatchKeep[string](), `{}`},
		{"reset", orchd.PatchReset[string](), `{"x":null}`},
		{"set", orchd.PatchSet("a"), `{"x":"a"}`},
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
	previous := orchd.Some("old")
	if got := previous.Patched(orchd.PatchKeep[string]()); got != previous {
		t.Errorf("a kept field gives %+v, want the previous value", got)
	}
	if got := previous.Patched(orchd.PatchReset[string]()); got.Set {
		t.Errorf("a reset field gives %+v, want absent", got)
	}
	if got := previous.Patched(orchd.PatchSet("new")); got != orchd.Some("new") {
		t.Errorf("a set field gives %+v, want new", got)
	}
	if got := (orchd.Optional[string]{}).Patched(orchd.PatchKeep[string]()); got.Set {
		t.Errorf("a kept field with no previous value gives %+v, want absent", got)
	}
}

func TestPatchSetOrKeepFromAPointer(t *testing.T) {
	if !orchd.PatchSetOrKeep[string](nil).IsZero() {
		t.Errorf("a nil pointer does not keep the field")
	}
	value := "a"
	if got, ok := orchd.PatchSetOrKeep(&value).Value(); !ok || got != "a" {
		t.Errorf("a pointer to a does not set the field to a: %q, %t", got, ok)
	}
}

func TestPatchValueIsZeroUnlessSet(t *testing.T) {
	if value, ok := orchd.PatchReset[string]().Value(); ok || value != "" {
		t.Errorf("a reset field has a value: %q, %t", value, ok)
	}
	if value, ok := orchd.PatchKeep[string]().Value(); ok || value != "" {
		t.Errorf("a kept field has a value: %q, %t", value, ok)
	}
}
