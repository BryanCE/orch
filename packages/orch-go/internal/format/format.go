// Package format contains deterministic human-readable formatting helpers.
package format

import (
	"encoding/json"
	"math"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
)

// FormatTimestamp formats an epoch-millisecond timestamp for deterministic human-readable output.
func FormatTimestamp(timestamp float64, precision string) string {
	if math.IsNaN(timestamp) || math.IsInf(timestamp, 0) || math.Abs(timestamp) > 8.64e15 {
		return "?"
	}
	when := time.UnixMilli(int64(timestamp)).UTC()
	formatted := when.Format("2006-01-02 15:04:05.000Z07:00")
	if precision == "minute" {
		return formatted[:16]
	}
	return formatted[:19]
}

// FormatHostOffline describes a host whose link is down.
func FormatHostOffline(host string, lastSeen *float64, now float64) string {
	if lastSeen == nil {
		return host + " never reached"
	}
	return host + " offline, last seen " + FormatAgeAt(*lastSeen, now) + " ago"
}

// AgeValue is one JSON value shape FormatAge can read.
type AgeValue interface {
	isAgeValue()
}

type AgeMilliseconds float64
type AgeInteger int
type AgeJSONNumber json.Number
type AgeDate string
type AgeOther struct{}

func (AgeMilliseconds) isAgeValue() {}
func (AgeInteger) isAgeValue()      {}
func (AgeJSONNumber) isAgeValue()   {}
func (AgeDate) isAgeValue()         {}
func (AgeOther) isAgeValue()        {}

// FormatAge formats how long before now the instant a JSON value names was, coarsest unit first: 42s, 5m, 3h, 2d.
// The value may be a number of milliseconds or a date string; `?` for one that names no instant.
func FormatAge(value AgeValue, now float64) string {
	var when float64
	switch typed := value.(type) {
	case AgeMilliseconds:
		when = float64(typed)
	case AgeInteger:
		when = float64(typed)
	case AgeJSONNumber:
		parsed, err := json.Number(typed).Float64()
		if err != nil {
			return "?"
		}
		when = parsed
	case AgeDate:
		parsed, ok := parseDate(string(typed))
		if !ok {
			return "?"
		}
		when = parsed
	case AgeOther:
		return "?"
	}
	return FormatAgeAt(when, now)
}

// FormatAgeAt formats how long before now the instant when was, both in milliseconds: 42s, 5m, 3h, 2d.
// `?` for a value that names no instant.
func FormatAgeAt(when, now float64) string {
	if math.IsNaN(when) || math.IsInf(when, 0) || math.Abs(when) > 8.64e15 {
		return "?"
	}
	seconds := math.Max(0, math.Floor((now-when)/units.MSPerSecond))
	switch {
	case seconds < units.SecondsPerMinute:
		return strconv.FormatFloat(seconds, 'f', 0, 64) + "s"
	case seconds < units.SecondsPerHour:
		return strconv.FormatFloat(math.Floor(seconds/units.SecondsPerMinute), 'f', 0, 64) + "m"
	case seconds < units.SecondsPerDay:
		return strconv.FormatFloat(math.Floor(seconds/units.SecondsPerHour), 'f', 0, 64) + "h"
	default:
		return strconv.FormatFloat(math.Floor(seconds/units.SecondsPerDay), 'f', 0, 64) + "d"
	}
}

func parseDate(value string) (float64, bool) {
	value = js.Trim(value)
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return float64(parsed.UnixMilli()), true
		}
	}
	if numeric, err := strconv.ParseFloat(value, 64); err == nil {
		return numeric, true
	}
	return 0, false
}
