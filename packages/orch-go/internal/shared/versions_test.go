package shared

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestVersions(t *testing.T) {
	if got := ExtractVersion("tool v1.2.3"); got != orchd.Some("1.2.3") {
		t.Fatalf("extract = %v", got)
	}
	if got, err := CompareVersions("1.2.3-alpha", "1.2.3"); err != nil || got >= 0 {
		t.Fatalf("compare = %d, %v", got, err)
	}
	if got, err := CompareVersions("1.4.0", "1.2.0"); err != nil || got != 2 {
		t.Fatalf("compare minor = %d, %v", got, err)
	}
	if got, err := CompareVersions("1.0.0-alpha.2", "1.0.0-alpha.5"); err != nil || got != -3 {
		t.Fatalf("compare prerelease = %d, %v", got, err)
	}
	if !VersionInRange("1.2.3", ">=1.0.0 <2.0.0") {
		t.Fatal("range rejected")
	}
}
