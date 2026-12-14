package claude

// StopWakesLater reports whether a Stop carries work in flight that wakes the session later: a background task
// or a session cron. The main loop stopped, but the turn that ends does not end the run.
func StopWakesLater(stop *Record) bool {
	return listLength(stop.Get("background_tasks"))+listLength(stop.Get("session_crons")) > 0
}

// listLength is the number of items in a list, or zero when the value is no list.
func listLength(value any) int {
	items, ok := value.([]any)
	if !ok {
		return 0
	}
	return len(items)
}
