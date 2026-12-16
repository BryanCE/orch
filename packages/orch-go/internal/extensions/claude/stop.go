package claude

// stopWakesLater reports whether a Stop carries work in flight that wakes the session later: a background task
// or a session cron. The main loop stopped, but the turn that ends does not end the run.
func stopWakesLater(stop hookPayload) bool {
	return stop.wakesLater
}
