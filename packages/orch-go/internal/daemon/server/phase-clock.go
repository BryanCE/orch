// Package server contains daemon server helpers.
package server

import (
	"math"
	"time"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// phaseClock closes named phases and reports milliseconds spent in each.
type phaseClock struct {
	last  time.Time
	now   func() time.Time
	spent map[string]float64
}

// NewPhaseClock constructs a phase clock from a millisecond clock.
func NewPhaseClock(now func() time.Time) *phaseClock {
	return &phaseClock{last: now(), now: now, spent: map[string]float64{}}
}

// Lap closes the phase running since the last lap, under this name.
func (p *phaseClock) Lap(phase string) {
	at := p.now()
	p.spent[phase] = math.Round(float64(at.Sub(p.last)) / float64(time.Millisecond))
	p.last = at
}

// Phases returns milliseconds spent in each named phase.
func (p *phaseClock) Phases() map[string]float64 {
	result := make(map[string]float64, len(p.spent))
	for key, value := range p.spent {
		result[key] = value
	}
	return result
}

// LogFields returns the milliseconds spent in each phase as log fields.
func (p *phaseClock) LogFields() []types.LogField {
	fields := make([]types.LogField, 0, len(p.spent))
	for phase, milliseconds := range p.spent {
		fields = append(fields, orchlog.Number(phase, milliseconds))
	}
	return fields
}
