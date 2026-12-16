package session

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// usageCost is a session cost: a bare number, or an object whose `total` is the number.
type usageCost struct{ total float64 }

func (c *usageCost) UnmarshalJSON(raw []byte) error {
	var number float64
	if json.Unmarshal(raw, &number) == nil {
		c.total = number
		return nil
	}
	var record struct {
		Total orchd.Optional[float64] `json:"total"`
	}
	if bytes.TrimSpace(raw)[0] != '{' || json.Unmarshal(raw, &record) != nil {
		return errors.New("a cost is a number or an object")
	}
	if record.Total.Set {
		c.total = record.Total.Value
	}
	return nil
}

// isSessionUsage reports whether raw is token usage and cost: an object whose counts and cost, when present, are numbers.
func isSessionUsage(raw []byte) bool {
	var usage struct {
		Input      orchd.Optional[float64] `json:"input"`
		Output     orchd.Optional[float64] `json:"output"`
		CacheRead  orchd.Optional[float64] `json:"cacheRead"`
		CacheWrite orchd.Optional[float64] `json:"cacheWrite"`
		Cost       *usageCost              `json:"cost"`
	}
	return bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) && json.Unmarshal(raw, &usage) == nil
}

// SessionUsageCost returns the usage cost.
func SessionUsageCost(usage types.SessionUsage) float64 {
	var cost usageCost
	if len(usage.Cost) == 0 || cost.UnmarshalJSON(usage.Cost) != nil {
		return 0
	}
	return cost.total
}
