package shared_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestSpaceHelpers(t *testing.T) {
	one := "one"
	if !shared.SameSpace(orchd.Some(one), orchd.Some(one)) || !shared.WithinSpaceCeiling("", orchd.Optional[string]{}) {
		t.Fatal("space identity or open ceiling mismatch")
	}
	if got := shared.SpaceName(orchd.Some(one), map[string]string{"one": "named"}); got != orchd.Some("named") {
		t.Fatalf("SpaceName = %v", got)
	}
	items := []string{"a", "b"}
	if got := shared.ScopeToSpace(func(string) orchd.Optional[string] { return orchd.Some(one) }, items, func(item string) string { return item }, orchd.Some(one), false); len(got) != 2 {
		t.Fatalf("ScopeToSpace = %v", got)
	}
}
