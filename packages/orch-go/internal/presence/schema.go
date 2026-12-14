// Package presence owns the presence schema and append-only history helpers.
package presence

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// The one presence status.json schema stamp.
const PRESENCE_SCHEMA = 1

// The status history file name.
const STATUS_LOG_FILE = orchd.PresenceFilesStatusLog

// The agent result history file name.
const RESULTS_FILE = orchd.PresenceFilesResults

// The control outcome history file name.
const OUTCOMES_FILE = orchd.PresenceFilesOutcomes

// The council score history file name.
const SCORES_FILE = orchd.PresenceFilesScores
