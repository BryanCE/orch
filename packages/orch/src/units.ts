// Fixed units of time and size. A value a user could tune is a setting; these never change.

export const MS_PER_SECOND = 1_000;
export const SECONDS_PER_MINUTE = 60;
export const MINUTES_PER_HOUR = 60;
export const HOURS_PER_DAY = 24;
export const SECONDS_PER_HOUR = SECONDS_PER_MINUTE * MINUTES_PER_HOUR;
export const SECONDS_PER_DAY = SECONDS_PER_HOUR * HOURS_PER_DAY;
export const MS_PER_MINUTE = MS_PER_SECOND * SECONDS_PER_MINUTE;
export const MS_PER_HOUR = MS_PER_MINUTE * MINUTES_PER_HOUR;
export const MS_PER_DAY = MS_PER_HOUR * HOURS_PER_DAY;
export const NS_PER_MS = 1_000_000;

export const BYTES_PER_KIB = 1_024;
export const KIB_PER_MIB = 1_024;
export const BYTES_PER_MIB = BYTES_PER_KIB * KIB_PER_MIB;

/** The whole of a percentage. */
export const PERCENT = 100;

/** A file only its owner reads and writes. */
export const PRIVATE_FILE_MODE = 0o600;
/** A directory only its owner opens. */
export const PRIVATE_DIR_MODE = 0o700;
/** A file its owner writes and anyone runs. */
export const EXECUTABLE_FILE_MODE = 0o755;
