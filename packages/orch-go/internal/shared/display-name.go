package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// DisplayName is the name, or the key when there is none.
func DisplayName(name orchd.Optional[string], key string) string {
	if name.Set {
		return name.Value
	}
	return key
}
