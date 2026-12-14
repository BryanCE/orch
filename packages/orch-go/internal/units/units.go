// Package units contains fixed units of time and size.
package units

const (
	MSPerSecond        = 1_000
	SecondsPerMinute   = 60
	MinutesPerHour     = 60
	HoursPerDay        = 24
	SecondsPerHour     = SecondsPerMinute * MinutesPerHour
	SecondsPerDay      = SecondsPerHour * HoursPerDay
	MSPerMinute        = MSPerSecond * SecondsPerMinute
	msPerHour          = MSPerMinute * MinutesPerHour
	MSPerDay           = msPerHour * HoursPerDay
	NSPerMS            = 1_000_000
	BytesPerKiB        = 1_024
	KiBPerMiB          = 1_024
	BytesPerMiB        = BytesPerKiB * KiBPerMiB
	percent            = 100
	PrivateFileMode    = 0o600
	PrivateDirMode     = 0o700
	executableFileMode = 0o755
)
