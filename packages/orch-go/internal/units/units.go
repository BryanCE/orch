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
	MSPerHour          = MSPerMinute * MinutesPerHour
	MSPerDay           = MSPerHour * HoursPerDay
	NSPerMS            = 1_000_000
	BytesPerKiB        = 1_024
	KiBPerMiB          = 1_024
	BytesPerMiB        = BytesPerKiB * KiBPerMiB
	Percent            = 100
	PrivateFileMode    = 0o600
	PrivateDirMode     = 0o700
	ExecutableFileMode = 0o755
)
