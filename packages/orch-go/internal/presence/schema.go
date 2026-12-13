// Package presence owns the presence schema and append-only history helpers.
package presence

// The one presence status.json schema stamp.
const PRESENCE_SCHEMA = 1

// The status history file name.
const STATUS_LOG_FILE = "status.jsonl"

// The agent result history file name.
const RESULTS_FILE = "results.jsonl"

// The control outcome history file name.
const OUTCOMES_FILE = "outcomes.jsonl"

// The council score history file name.
const SCORES_FILE = "scores.jsonl"
