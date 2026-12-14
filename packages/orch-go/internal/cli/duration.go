package cli

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

// duration_forms describes the accepted duration inputs.
const duration_forms = "milliseconds, a date/time, or an age like 30s, 10m, 2h, 1d"

var agePattern = regexp.MustCompile(`^(\d+)([smhd])$`)

func readDuration(text string) (kind string, value float64, err error) {
	if js.Trim(text) != "" {
		if number, parseErr := strconv.ParseFloat(text, 64); parseErr == nil && !math.IsInf(number, 0) && !math.IsNaN(number) {
			return "count", number, nil
		}
	}
	if match := agePattern.FindStringSubmatch(text); match != nil {
		count, _ := strconv.ParseFloat(match[1], 64)
		multiplier := map[string]float64{"s": 1000, "m": 60000, "h": 3600000, "d": 86400000}[match[2]]
		return "age", count * multiplier, nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.000Z07:00", "2006-01-02T15:04:05Z07:00", "2006-01-02", time.RFC1123, time.RFC1123Z} {
		if parsed, parseErr := time.Parse(layout, text); parseErr == nil {
			return "date", float64(parsed.UnixMilli()), nil
		}
	}
	return "", 0, fmt.Errorf("invalid duration %q: expected %s", text, duration_forms)
}

// DurationInstant parses an instant from milliseconds, an age relative to now, or a date/time.
func DurationInstant(text string, now float64) (float64, error) {
	kind, value, err := readDuration(text)
	if err != nil {
		return 0, err
	}
	if kind == "age" {
		return now - value, nil
	}
	return value, nil
}

// DurationSpan parses a span from milliseconds, an age, or the time remaining until a date/time.
func DurationSpan(text string, now float64) (float64, error) {
	kind, value, err := readDuration(text)
	if err != nil {
		return 0, err
	}
	if kind == "date" {
		return value - now, nil
	}
	return value, nil
}
