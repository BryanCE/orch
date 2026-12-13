package shared

import "testing"

func TestSpaceHelpers(t *testing.T) {
	one := "one"
	if !SameSpace(&one, &one) || !WithinSpaceCeiling(nil, nil) {
		t.Fatal("space identity or open ceiling mismatch")
	}
	if got := SpaceName(&one, map[string]string{"one": "named"}); got == nil || *got != "named" {
		t.Fatalf("SpaceName = %v", got)
	}
	items := []string{"a", "b"}
	if got := ScopeToSpace(func(key *string) *string { return &one }, items, func(item string) *string { return &item }, &one, false); len(got) != 2 {
		t.Fatalf("ScopeToSpace = %v", got)
	}
}
