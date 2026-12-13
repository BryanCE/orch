package session

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IsSessionUsage reports whether value is token usage and cost.
func IsSessionUsage(value any) bool {
	m, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for _, key := range []string{"input", "output", "cacheRead", "cacheWrite"} {
		if v, ok := m[key]; ok {
			if _, numeric := v.(float64); !numeric {
				return false
			}
		}
	}
	if cost, ok := m["cost"]; ok {
		if _, numeric := cost.(float64); !numeric {
			cm, record := cost.(map[string]any)
			if !record {
				return false
			}
			if total, exists := cm["total"]; exists {
				if _, numeric := total.(float64); !numeric {
					return false
				}
			}
		}
	}
	return true
}

// SessionUsageCost returns the usage cost.
func SessionUsageCost(usage types.SessionUsage) float64 {
	var cost any
	if len(usage.Cost) == 0 {
		return 0
	}
	if json.Unmarshal(usage.Cost, &cost) != nil {
		return 0
	}
	if n, ok := cost.(float64); ok {
		return n
	}
	if m, ok := cost.(map[string]any); ok {
		if n, ok := m["total"].(float64); ok {
			return n
		}
	}
	return 0
}
