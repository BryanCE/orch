package shared

import "github.com/BryanCE/orch/packages/orch-go/internal/types"

// DescribeHandle renders a native handle without falling back to Object.prototype.toString.
func DescribeHandle(handle string) string { return handle }

// IsBackendId reports whether value names a supported backend.
func IsBackendId(value string) bool { return types.BackendId(value).Valid() }
