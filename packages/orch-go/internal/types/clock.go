package types

import "time"

// Millis is the wire and store form of an instant: milliseconds since the Unix epoch.
func Millis(at time.Time) float64 {
	return float64(at.UnixMilli())
}
